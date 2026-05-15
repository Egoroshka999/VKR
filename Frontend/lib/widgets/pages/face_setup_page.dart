import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:frontend/data/api_client.dart';

class FaceSetupPage extends StatefulWidget {
  const FaceSetupPage({super.key, required this.isEnabled});

  final bool isEnabled;

  @override
  State<FaceSetupPage> createState() => _FaceSetupPageState();
}

class _FaceSetupPageState extends State<FaceSetupPage> {
  late bool _enabled;
  bool _loading = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _enabled = widget.isEnabled;
  }

  Future<void> _captureAndEnroll() async {
    setState(() {
      _loading = true;
      _error = null;
    });

    try {
      final picker = ImagePicker();
      final image = await picker.pickImage(
        source: ImageSource.camera,
        preferredCameraDevice: CameraDevice.front,
        imageQuality: 85,
        maxWidth: 1600,
      );
      if (image == null) {
        setState(() => _loading = false);
        return;
      }

      final api = await ApiClient.create();
      await api.enrollFace(imagePath: image.path);

      if (!mounted) return;
      setState(() {
        _enabled = true;
        _loading = false;
      });
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('Вход по лицу сохранён')));
      Navigator.of(context).pop(true);
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e.toString();
        _loading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(title: const Text('Вход по лицу')),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          Container(
            padding: const EdgeInsets.all(24),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(28),
              gradient: const LinearGradient(
                colors: [Color(0xFF1B5E20), Color(0xFF0F2A18)],
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: 56,
                  height: 56,
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(18),
                  ),
                  child: const Icon(Icons.face_retouching_natural, size: 30),
                ),
                const SizedBox(height: 18),
                Text(
                  _enabled ? 'Лицо уже привязано' : 'Подключите быстрый вход',
                  style: theme.textTheme.headlineSmall?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: Colors.white,
                  ),
                ),
                const SizedBox(height: 10),
                Text(
                  _enabled
                      ? 'Можно обновить фото, если хотите переснять шаблон.'
                      : 'Сделайте фото с фронтальной камеры, и следующий вход можно будет выполнить без пароля.',
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: Colors.white.withValues(alpha: 0.86),
                    height: 1.45,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 20),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(18),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Как получить лучший результат',
                    style: theme.textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: 12),
                  const Text(
                    'Смотрите прямо в камеру и держите телефон на уровне глаз.',
                  ),
                  const SizedBox(height: 8),
                  const Text(
                    'Снимайте при ровном свете, без сильной тени на лице.',
                  ),
                  const SizedBox(height: 8),
                  const Text('В кадре должно быть только одно лицо.'),
                ],
              ),
            ),
          ),
          if (_error != null) ...[
            const SizedBox(height: 16),
            Text(_error!, style: const TextStyle(color: Colors.redAccent)),
          ],
          const SizedBox(height: 24),
          FilledButton.icon(
            onPressed: _loading ? null : _captureAndEnroll,
            icon: _loading
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : Icon(_enabled ? Icons.autorenew : Icons.camera_alt_outlined),
            label: Text(_enabled ? 'Обновить фото лица' : 'Сканировать лицо'),
            style: FilledButton.styleFrom(
              padding: const EdgeInsets.symmetric(vertical: 16),
            ),
          ),
        ],
      ),
    );
  }
}
