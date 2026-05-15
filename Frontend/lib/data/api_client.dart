import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class ApiClient {
  ApiClient._(this._dio);

  static const FlutterSecureStorage _storage = FlutterSecureStorage();

  static Future<ApiClient> create() async {
    final baseUrl = dotenv.get('API_BASE_URL');
    final dio = Dio(
      BaseOptions(
        baseUrl: baseUrl,
        connectTimeout: const Duration(seconds: 10),
        receiveTimeout: const Duration(seconds: 20),
        headers: {'Content-Type': 'application/json'},
      ),
    );

    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          final token = await _storage.read(key: 'access_token');
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: (e, handler) async {
          handler.next(e);
        },
      ),
    );

    return ApiClient._(dio);
  }

  final Dio _dio;

  Future<String> register({
    required String name,
    required String email,
    required String phone,
    required String password,
  }) async {
    try {
      final res = await _dio.post(
        '/api/v1/users/register',
        data: {
          'name': name,
          'email': email,
          'phone': phone,
          'password': password,
        },
      );

      if (res.statusCode == 200 || res.statusCode == 201) {
        final data = res.data;
        return (data is Map && data['message'] is String)
            ? data['message'] as String
            : 'Регистрация успешна';
      }

      throw Exception(extractErrorMessage(res.data, res.statusCode));
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<String> login({
    required String login,
    required String password,
  }) async {
    try {
      final res = await _dio.post(
        '/api/v1/users/login',
        data: {'login': login, 'password': password},
      );

      final token = res.data['token'] as String?;
      if (token == null || token.isEmpty) {
        throw Exception('Не получен токен');
      }

      await _saveToken(token);
      return token;
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<String> loginWithFace({required String imagePath}) async {
    try {
      final formData = FormData.fromMap({
        'image': await MultipartFile.fromFile(
          imagePath,
          filename: 'face-login.jpg',
        ),
      });

      final res = await _dio.post('/api/v1/users/face/login', data: formData);
      final token = res.data['token'] as String?;
      if (token == null || token.isEmpty) {
        throw Exception('Не получен токен');
      }

      await _saveToken(token);
      final user = _extractUser(res.data);
      if (user != null) {
        await _cacheUser(user);
      }
      return token;
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<void> enrollFace({required String imagePath}) async {
    try {
      final formData = FormData.fromMap({
        'image': await MultipartFile.fromFile(
          imagePath,
          filename: 'face-enroll.jpg',
        ),
      });

      await _dio.post('/api/v1/users/face/enroll', data: formData);
      await _storage.write(key: 'face_enrolled', value: 'true');
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<bool> getFaceStatus() async {
    try {
      final res = await _dio.get('/api/v1/users/face/status');
      final enrolled = res.data is Map<String, dynamic>
          ? (res.data['face_enrolled'] == true)
          : false;
      await _storage.write(
        key: 'face_enrolled',
        value: enrolled ? 'true' : 'false',
      );
      return enrolled;
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<UserDto> getProfile() async {
    try {
      final res = await _dio.get('/api/v1/users/profile');

      final data = res.data;
      Map<String, dynamic>? map;
      if (data is Map<String, dynamic>) {
        if (data['user'] is Map<String, dynamic>) {
          map = data['user'] as Map<String, dynamic>;
        } else {
          map = data;
        }
      }

      if (map == null) {
        throw Exception('Неожиданный ответ профиля');
      }

      return UserDto.fromJson(map);
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<UserDto> getProfileAndCache() async {
    final user = await getProfile();
    await _cacheUser(user);
    return user;
  }

  Future<UserDto> updateProfile({
    required String name,
    required String email,
    required String phone,
  }) async {
    try {
      final res = await _dio.put(
        '/api/v1/users/profile',
        data: {'name': name, 'email': email, 'phone': phone},
      );

      if (res.data is! Map<String, dynamic>) {
        throw Exception('Неожиданный ответ профиля');
      }

      final user = UserDto.fromJson(res.data as Map<String, dynamic>);
      await _cacheUser(user);
      return user;
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<void> changePassword({
    required String currentPassword,
    required String newPassword,
  }) async {
    try {
      await _dio.post(
        '/api/v1/users/change-password',
        data: {
          'current_password': currentPassword,
          'new_password': newPassword,
        },
      );
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<String> generateQr() async {
    try {
      final res = await _dio.post('/api/v1/users/generate-qr');
      final token = res.data['token'] as String?;
      if (token == null || token.isEmpty) {
        throw Exception('Токен для QR не получен');
      }
      return token;
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<List<ProductDto>> getProducts({
    int limit = 10,
    int offset = 0,
    String? category,
    String? search,
  }) async {
    final res = await _dio.get(
      '/api/v1/products',
      queryParameters: {
        'limit': limit,
        'offset': offset,
        if (category != null && category.trim().isNotEmpty)
          'category': category.trim(),
        if (search != null && search.trim().isNotEmpty) 'search': search.trim(),
      },
    );

    if (res.statusCode != 200) {
      throw Exception('Ошибка загрузки продуктов (${res.statusCode})');
    }

    final data = res.data;
    if (data is! List) {
      throw Exception('Некорректный ответ сервера: ожидался массив продуктов');
    }

    return data
        .map((e) => ProductDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<ProductDto> getProductById(int id) async {
    const pageSize = 20;
    var offset = 0;

    while (true) {
      final page = await getProducts(limit: pageSize, offset: offset);
      if (page.isEmpty) break;

      for (final p in page) {
        if (p.id == id) return p;
      }

      if (page.length < pageSize) break;
      offset += page.length;
    }

    throw Exception('Продукт не найден');
  }

  Future<MarkingCheckResultDto> checkMarking({required String code}) async {
    try {
      final res = await _dio.post(
        '/api/v1/marking/check',
        data: {'code': code},
      );

      if (res.data is! Map<String, dynamic>) {
        throw Exception('Некорректный ответ проверки маркировки');
      }

      return MarkingCheckResultDto.fromJson(res.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw Exception(
        extractErrorMessage(e.response?.data, e.response?.statusCode),
      );
    }
  }

  Future<List<PharmacyDto>> listPharmacies() async {
    final res = await _dio.get('/api/v1/pharmacies');
    final list = res.data as List<dynamic>?;
    if (list == null) return [];
    return list
        .map((e) => PharmacyDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<List<PurchaseHistoryDto>> getPurchaseHistory() async {
    final res = await _dio.get('/api/v1/users/purchase-history');

    if (res.statusCode != 200) {
      throw Exception('Ошибка загрузки истории покупок (${res.statusCode})');
    }

    final data = res.data;
    if (data is! List) {
      throw Exception('Некорректный ответ сервера: ожидался список покупок');
    }

    return data
        .map((e) => PurchaseHistoryDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<List<ProductDto>> getFavoriteProducts() async {
    final res = await _dio.get(
      '/api/v1/lists',
      queryParameters: {'list': 'favorites'},
    );

    if (res.statusCode != 200) {
      throw Exception('Ошибка загрузки избранного (${res.statusCode})');
    }

    final data = res.data;
    if (data is! List) {
      throw Exception('Некорректный ответ сервера: ожидался список продуктов');
    }

    return data
        .map((e) => ProductDto.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<void> addToFavorites(int productId) async {
    final res = await _dio.post(
      '/api/v1/lists',
      queryParameters: {'list': 'favorites'},
      data: {'product_id': productId},
    );

    if (res.statusCode != 200 && res.statusCode != 201) {
      throw Exception('Ошибка добавления в избранное (${res.statusCode})');
    }
  }

  Future<void> removeFromFavorites(int productId) async {
    final res = await _dio.delete(
      '/api/v1/lists',
      queryParameters: {'list': 'favorites'},
      data: {'product_id': productId},
    );

    if (res.statusCode != 200 && res.statusCode != 204) {
      throw Exception('Ошибка удаления из избранного (${res.statusCode})');
    }
  }

  static Future<void> _saveToken(String token) async {
    await _storage.write(key: 'access_token', value: token);
  }

  static Future<void> _cacheUser(UserDto user) async {
    await _storage.write(key: 'user_name', value: user.name);
    await _storage.write(key: 'user_phone', value: user.phone);
    await _storage.write(key: 'user_email', value: user.email);
    await _storage.write(
      key: 'face_enrolled',
      value: user.faceEnrolled ? 'true' : 'false',
    );
  }

  static UserDto? _extractUser(dynamic data) {
    if (data is Map<String, dynamic> && data['user'] is Map<String, dynamic>) {
      return UserDto.fromJson(data['user'] as Map<String, dynamic>);
    }
    return null;
  }
}

class ProductDto {
  final int? id;
  final String category;
  final String name;
  final String description;
  final String imageUrl;
  final bool requiresPrescription;

  ProductDto({
    this.id,
    required this.category,
    required this.name,
    required this.description,
    required this.imageUrl,
    required this.requiresPrescription,
  });

  factory ProductDto.fromJson(Map<String, dynamic> json) => ProductDto(
    id: json['ID'] as int?,
    category: json['Category'] as String,
    name: json['Name'] as String,
    description: json['Description'] as String,
    imageUrl: json['ImageURL'] as String? ?? json['ImageUrl'] as String? ?? '',
    requiresPrescription: json['RequiresPrescription'] as bool,
  );

  Map<String, dynamic> toJson() => {
    if (id != null) 'id': id,
    'category': category,
    'name': name,
    'description': description,
    'imageURL': imageUrl,
    'requiresPrescription': requiresPrescription,
  };
}

class MarkingCheckResultDto {
  final String code;
  final String productName;
  final bool saleAllowed;
  final String status;
  final String statusTitle;
  final String statusMessage;
  final List<String> checks;
  final String country;
  final String manufacturer;
  final String category;
  final String expiryTitle;
  final String expiryDate;
  final List<String> indications;
  final String internationalName;
  final String description;
  final String packageInfo;
  final List<MarkingDetailDto> details;

  MarkingCheckResultDto({
    required this.code,
    required this.productName,
    required this.saleAllowed,
    required this.status,
    required this.statusTitle,
    required this.statusMessage,
    required this.checks,
    required this.country,
    required this.manufacturer,
    required this.category,
    required this.expiryTitle,
    required this.expiryDate,
    required this.indications,
    required this.internationalName,
    required this.description,
    required this.packageInfo,
    required this.details,
  });

  factory MarkingCheckResultDto.fromJson(Map<String, dynamic> json) {
    String text(String snake, [String? camel]) =>
        (json[snake] ?? (camel == null ? null : json[camel]) ?? '').toString();

    List<String> stringList(String key) {
      final value = json[key];
      if (value is! List) return const [];
      return value.map((e) => e.toString()).toList();
    }

    List<MarkingDetailDto> detailList() {
      final value = json['details'];
      if (value is! List) return const [];
      return value
          .whereType<Map<String, dynamic>>()
          .map(MarkingDetailDto.fromJson)
          .where((e) => e.label.isNotEmpty && e.value.isNotEmpty)
          .toList();
    }

    return MarkingCheckResultDto(
      code: text('code'),
      productName: text('product_name', 'productName'),
      saleAllowed: json['sale_allowed'] == true || json['saleAllowed'] == true,
      status: text('status'),
      statusTitle: text('status_title', 'statusTitle'),
      statusMessage: text('status_message', 'statusMessage'),
      checks: stringList('checks'),
      country: text('country'),
      manufacturer: text('manufacturer'),
      category: text('category'),
      expiryTitle: text('expiry_title', 'expiryTitle'),
      expiryDate: text('expiry_date', 'expiryDate'),
      indications: stringList('indications'),
      internationalName: text('international_name', 'internationalName'),
      description: text('description'),
      packageInfo: text('package_info', 'packageInfo'),
      details: detailList(),
    );
  }
}

class MarkingDetailDto {
  final String label;
  final String value;

  const MarkingDetailDto({required this.label, required this.value});

  factory MarkingDetailDto.fromJson(Map<String, dynamic> json) {
    return MarkingDetailDto(
      label: (json['label'] ?? '').toString(),
      value: (json['value'] ?? '').toString(),
    );
  }
}

class PharmacyDto {
  final int? id;
  final String name;
  final String city;
  final String address;

  PharmacyDto({
    this.id,
    required this.name,
    required this.city,
    required this.address,
  });

  factory PharmacyDto.fromJson(Map<String, dynamic> json) => PharmacyDto(
    id: json['ID'] as int?,
    name: json['Name'] as String,
    city: json['City'] as String,
    address: json['Address'] as String,
  );

  Map<String, dynamic> toJson() => {
    if (id != null) 'ID': id,
    'Name': name,
    'City': city,
    'Address': address,
  };
}

class UserDto {
  final int id;
  final String name;
  final String email;
  final String phone;
  final bool faceEnrolled;

  UserDto({
    required this.id,
    required this.name,
    required this.email,
    required this.phone,
    required this.faceEnrolled,
  });

  factory UserDto.fromJson(Map<String, dynamic> json) {
    int toInt(dynamic v) =>
        v is int ? v : int.tryParse(v?.toString() ?? '') ?? 0;

    return UserDto(
      id: toInt(json['ID'] ?? json['id']),
      name: (json['Name'] ?? json['name'] ?? '').toString(),
      email: (json['Email'] ?? json['email'] ?? '').toString(),
      phone: (json['Phone'] ?? json['phone'] ?? '').toString(),
      faceEnrolled:
          json['face_enrolled'] == true || json['FaceEnrolled'] == true,
    );
  }

  Map<String, dynamic> toJson() => {
    'ID': id,
    'Name': name,
    'Email': email,
    'Phone': phone,
    'face_enrolled': faceEnrolled,
  };
}

class PurchaseHistoryDto {
  final int id;
  final String pharmacyName;
  final String pharmacyAddress;
  final String summary;
  final String status;
  final int itemCount;
  final int totalAmount;
  final DateTime purchasedAt;

  PurchaseHistoryDto({
    required this.id,
    required this.pharmacyName,
    required this.pharmacyAddress,
    required this.summary,
    required this.status,
    required this.itemCount,
    required this.totalAmount,
    required this.purchasedAt,
  });

  factory PurchaseHistoryDto.fromJson(Map<String, dynamic> json) {
    int toInt(dynamic v) =>
        v is int ? v : int.tryParse(v?.toString() ?? '') ?? 0;

    DateTime toDate(dynamic v) {
      final raw = v?.toString() ?? '';
      return DateTime.tryParse(raw)?.toLocal() ??
          DateTime.fromMillisecondsSinceEpoch(0);
    }

    return PurchaseHistoryDto(
      id: toInt(json['id'] ?? json['ID']),
      pharmacyName: (json['pharmacy_name'] ?? '').toString(),
      pharmacyAddress: (json['pharmacy_address'] ?? '').toString(),
      summary: (json['summary'] ?? '').toString(),
      status: (json['status'] ?? '').toString(),
      itemCount: toInt(json['item_count']),
      totalAmount: toInt(json['total_amount']),
      purchasedAt: toDate(json['purchased_at']),
    );
  }
}

String extractErrorMessage(dynamic data, [int? statusCode]) {
  if (data is Map<String, dynamic>) {
    if (data['details'] is Map<String, dynamic>) {
      final details = data['details'] as Map<String, dynamic>;
      return details.entries.map((e) => '${e.key}: ${e.value}').join(', ');
    }

    if (data['message'] is String) {
      return data['message'] as String;
    }

    if (data['error'] is String) {
      return data['error'] as String;
    }
  }
  return 'Ошибка запроса (HTTP $statusCode)';
}
