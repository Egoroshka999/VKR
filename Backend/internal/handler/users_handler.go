package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/StrelaDevelop/Backend/internal/model"
	"github.com/StrelaDevelop/Backend/internal/repository"
	"github.com/StrelaDevelop/Backend/internal/service"
	"github.com/StrelaDevelop/Backend/internal/util"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

type UsersHandler interface {
	Routes() chi.Router
}

type usersHandler struct {
	repo repository.UsersRepository
	jwt  service.JwtService
	face service.FaceAuthService
}

func NewUsersHandler(repo repository.UsersRepository, jwt service.JwtService, face service.FaceAuthService) UsersHandler {
	return &usersHandler{repo: repo, jwt: jwt, face: face}
}

func (h *usersHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/register", h.handleRegister)
	r.Post("/login", h.handleLogin)
	r.Post("/face/login", h.handleFaceLogin)
	r.With(h.jwt.AuthMiddleware()).Get("/face/status", h.handleFaceStatus)
	r.With(h.jwt.AuthMiddleware()).Post("/face/enroll", h.handleFaceEnroll)
	r.With(h.jwt.AuthMiddleware()).Get("/profile", h.handleProfile)
	r.With(h.jwt.AuthMiddleware()).Put("/profile", h.handleUpdateProfile)
	r.With(h.jwt.AuthMiddleware()).Post("/change-password", h.handleChangePassword)
	r.With(h.jwt.AuthMiddleware()).Get("/purchase-history", h.handlePurchaseHistory)
	r.With(h.jwt.AuthMiddleware()).Post("/generate-qr", h.handleGenerateQR)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Post("/balance", h.handleChangeBalance)
	r.With(h.jwt.AuthMiddleware()).With(h.jwt.AdminMiddleware()).Get("/{userID}/balance-history", h.handleGetBalanceHistory)

	return r
}

func (h *usersHandler) handleRegister(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name     *string `json:"name"`
		Phone    *string `json:"phone"`
		Email    *string `json:"email"`
		Password *string `json:"password"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name, req.Phone, req.Email, req.Password = util.TrimStringPointer(req.Name), util.TrimStringPointer(req.Phone), util.TrimStringPointer(req.Email), util.TrimStringPointer(req.Password)
	errors := util.ValidateUserRegisterFields(req.Name, req.Phone, req.Email, req.Password)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.Create(&model.User{Name: *req.Name, Phone: *req.Phone, Email: *req.Email, PasswordHash: string(hash)})
	if util.IsUniqueViolation(err) {
		util.RespondWithValidationError(w, map[string]string{"phone": "Пользователь с таким телефоном или email уже существует", "email": "Пользователь с таким телефоном или email уже существует"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]int64{"id": user.ID})
}

func (h *usersHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Login    *string `json:"login"`
		Password *string `json:"password"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Login, req.Password = util.TrimStringPointer(req.Login), util.TrimStringPointer(req.Password)
	errors := util.ValidateUserLoginFields(req.Login, req.Password)
	if len(errors) > 0 {
		util.RespondWithValidationError(w, errors)
		return
	}

	user, err := h.repo.GetByLogin(*req.Login)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithUnauthorizedError(w, "Неверный логин или пароль")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*req.Password))
	if err != nil {
		util.RespondWithUnauthorizedError(w, "Неверный логин или пароль")
		return
	}

	token, err := h.jwt.GenerateAuthToken(user.ID, user.IsAdmin)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{"token": token})
}

func (h *usersHandler) handleFaceLogin(w http.ResponseWriter, r *http.Request) {
	image, header, err := readMultipartImage(r, "image")
	if err != nil {
		util.RespondWithValidationError(w, map[string]string{"image": err.Error()})
		return
	}

	personID, err := h.face.Identify(r.Context(), image, header.Filename, header.Header.Get("Content-Type"))
	if err != nil {
		util.RespondWithUnauthorizedError(w, "Не удалось подтвердить личность по фото")
		log.Printf("%v\n", err)
		return
	}
	if personID == "" {
		util.RespondWithUnauthorizedError(w, "Лицо не распознано. Попробуйте еще раз при хорошем освещении")
		return
	}

	userID, err := strconv.ParseInt(personID, 10, 64)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("invalid person_id from face service: %q\n", personID)
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if user == nil || user.FaceEnrolledAt == nil {
		util.RespondWithUnauthorizedError(w, "Для этого аккаунта вход по лицу не настроен")
		return
	}

	token, err := h.jwt.GenerateAuthToken(user.ID, user.IsAdmin)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"token": token,
		"user": map[string]any{
			"id":            user.ID,
			"name":          user.Name,
			"email":         user.Email,
			"phone":         user.Phone,
			"face_enrolled": true,
		},
	})
}

func (h *usersHandler) handleFaceStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}
	if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
	})
}

func (h *usersHandler) handleFaceEnroll(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	image, header, err := readMultipartImage(r, "image")
	if err != nil {
		util.RespondWithValidationError(w, map[string]string{"image": err.Error()})
		return
	}

	if err := h.face.Enroll(r.Context(), strconv.FormatInt(userID, 10), image, header.Filename, header.Header.Get("Content-Type")); err != nil {
		util.RespondWithValidationError(w, map[string]string{"image": "Не удалось сохранить биометрию. Проверьте, что лицо хорошо видно"})
		log.Printf("%v\n", err)
		return
	}

	now := sql.NullTime{Time: time.Now().UTC(), Valid: true}
	if err := h.repo.SetFaceEnrolled(userID, now); err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"message":          "Вход по лицу подключен",
		"face_enrolled":    true,
		"face_enrolled_at": now.Time,
	})
}

func (h *usersHandler) handleProfile(w http.ResponseWriter, r *http.Request) {
	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.GetById(user_id)
	if err != nil || user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":               user.ID,
		"is_admin":         user.IsAdmin,
		"name":             user.Name,
		"phone":            user.Phone,
		"email":            user.Email,
		"balance":          user.Balance,
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
		"created_at":       user.CreatedAt,
	})
}

func (h *usersHandler) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Name  *string `json:"name"`
		Phone *string `json:"phone"`
		Email *string `json:"email"`
	}

	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Name = util.TrimStringPointer(req.Name)
	req.Phone = util.TrimStringPointer(req.Phone)
	req.Email = util.TrimStringPointer(req.Email)

	errorsMap := util.ValidateUserProfileUpdateFields(req.Name, req.Phone, req.Email)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	user, err := h.repo.UpdateProfile(userID, *req.Name, *req.Phone, *req.Email)
	if util.IsUniqueViolation(err) {
		util.RespondWithValidationError(w, map[string]string{
			"phone": "Пользователь с таким телефоном или email уже существует",
			"email": "Пользователь с таким телефоном или email уже существует",
		})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":               user.ID,
		"is_admin":         user.IsAdmin,
		"name":             user.Name,
		"phone":            user.Phone,
		"email":            user.Email,
		"balance":          user.Balance,
		"face_enrolled":    user.FaceEnrolledAt != nil,
		"face_enrolled_at": user.FaceEnrolledAt,
		"created_at":       user.CreatedAt,
	})
}

func (h *usersHandler) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	type request struct {
		CurrentPassword *string `json:"current_password"`
		NewPassword     *string `json:"new_password"`
	}

	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.CurrentPassword = util.TrimStringPointer(req.CurrentPassword)
	req.NewPassword = util.TrimStringPointer(req.NewPassword)

	errorsMap := util.ValidateUserPasswordChangeFields(req.CurrentPassword, req.NewPassword)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(*req.CurrentPassword)); err != nil {
		util.RespondWithUnauthorizedError(w, "Текущий пароль указан неверно")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	if err := h.repo.UpdatePasswordHash(userID, string(hash)); err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]string{"message": "Пароль обновлен"})
}

func (h *usersHandler) handlePurchaseHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	history, err := h.repo.GetPurchaseHistory(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	type responseEntry struct {
		ID              int64  `json:"id"`
		UserID          int64  `json:"user_id"`
		PharmacyID      *int64 `json:"pharmacy_id"`
		PharmacyName    string `json:"pharmacy_name"`
		PharmacyAddress string `json:"pharmacy_address"`
		Summary         string `json:"summary"`
		Status          string `json:"status"`
		ItemCount       int    `json:"item_count"`
		TotalAmount     int64  `json:"total_amount"`
		PurchasedAt     string `json:"purchased_at"`
		CreatedAt       string `json:"created_at"`
	}

	response := make([]responseEntry, len(history))
	for i, item := range history {
		response[i] = responseEntry{
			ID:              item.ID,
			UserID:          item.UserID,
			PharmacyID:      item.PharmacyID,
			PharmacyName:    item.PharmacyName,
			PharmacyAddress: item.PharmacyAddress,
			Summary:         item.Summary,
			Status:          item.Status,
			ItemCount:       item.ItemCount,
			TotalAmount:     item.TotalAmount,
			PurchasedAt:     item.PurchasedAt.Format(time.RFC3339),
			CreatedAt:       item.CreatedAt.Format(time.RFC3339),
		}
	}

	util.RespondWithDocument(w, response)
}

func (h *usersHandler) handleGenerateQR(w http.ResponseWriter, r *http.Request) {
	user_id, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	user, err := h.repo.GetById(user_id)
	if err != nil || user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	token, err := h.jwt.GenerateLoyaltyToken(user.ID, user.Balance)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{"token": token})
}

func (h *usersHandler) handleChangeBalance(w http.ResponseWriter, r *http.Request) {
	type request struct {
		UserID *int64  `json:"user_id"`
		Delta  *int64  `json:"delta"`
		Reason *string `json:"reason"`
	}

	req := request{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithValidationError(w, map[string]string{"(body)": "Неверный формат тела запроса"})
		return
	}

	req.Reason = util.TrimStringPointer(req.Reason)
	errorsMap := util.ValidateUserBalanceChangeFields(req.UserID, req.Delta, req.Reason)
	if len(errorsMap) > 0 {
		util.RespondWithValidationError(w, errorsMap)
		return
	}

	adminID, err := h.jwt.GetUserId(r)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	change, err := h.repo.ChangeBalance(*req.UserID, adminID, *req.Delta, *req.Reason)
	if err == sql.ErrNoRows {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	} else if errors.Is(err, repository.ErrNegativeBalance) {
		util.RespondWithValidationError(w, map[string]string{"delta": "Недостаточно баллов для списания"})
		return
	} else if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	util.RespondWithDocument(w, map[string]any{
		"id":             change.ID,
		"user_id":        change.UserID,
		"changed_by":     change.ChangedByUserID,
		"delta":          change.Delta,
		"balance_before": change.BalanceBefore,
		"balance_after":  change.BalanceAfter,
		"reason":         change.Reason,
		"created_at":     change.CreatedAt,
	})
}

func (h *usersHandler) handleGetBalanceHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID <= 0 {
		util.RespondWithValidationError(w, map[string]string{"user_id": "Некорректный ID пользователя"})
		return
	}

	user, err := h.repo.GetById(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	} else if user == nil {
		util.RespondWithNotFoundError(w, "Пользователь не найден")
		return
	}

	changes, err := h.repo.GetBalanceHistory(userID)
	if err != nil {
		util.RespondWithInternalError(w)
		log.Printf("%v\n", err)
		return
	}

	type responseEntry struct {
		ID                int64   `json:"id"`
		UserID            int64   `json:"user_id"`
		ChangedByUserID   *int64  `json:"changed_by_user_id"`
		ChangedByUserName *string `json:"changed_by_user_name"`
		Delta             int64   `json:"delta"`
		BalanceBefore     int64   `json:"balance_before"`
		BalanceAfter      int64   `json:"balance_after"`
		Reason            string  `json:"reason"`
		CreatedAt         string  `json:"created_at"`
	}

	response := make([]responseEntry, len(changes))
	for i, change := range changes {
		response[i] = responseEntry{
			ID:                change.ID,
			UserID:            change.UserID,
			ChangedByUserID:   change.ChangedByUserID,
			ChangedByUserName: change.ChangedByUserName,
			Delta:             change.Delta,
			BalanceBefore:     change.BalanceBefore,
			BalanceAfter:      change.BalanceAfter,
			Reason:            change.Reason,
			CreatedAt:         change.CreatedAt.Format(time.RFC3339),
		}
	}

	util.RespondWithDocument(w, response)
}

func readMultipartImage(r *http.Request, fieldName string) ([]byte, *multipart.FileHeader, error) {
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return nil, nil, fmt.Errorf("не удалось прочитать multipart-данные")
	}

	file, header, err := r.FormFile(fieldName)
	if err != nil {
		return nil, nil, fmt.Errorf("файл %s обязателен", fieldName)
	}
	defer file.Close()

	if header.Size == 0 {
		return nil, nil, fmt.Errorf("пустое изображение")
	}

	payload, err := io.ReadAll(file)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось прочитать изображение")
	}

	return payload, header, nil
}
