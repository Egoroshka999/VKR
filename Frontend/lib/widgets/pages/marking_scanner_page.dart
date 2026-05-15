import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'package:frontend/data/api_client.dart';
import 'package:frontend/widgets/pages/marking_result_page.dart';

class MarkingScannerPage extends StatefulWidget {
  const MarkingScannerPage({super.key});

  @override
  State<MarkingScannerPage> createState() => _MarkingScannerPageState();
}

class _MarkingScannerPageState extends State<MarkingScannerPage> {
  final MobileScannerController _controller = MobileScannerController(
    formats: const [BarcodeFormat.dataMatrix, BarcodeFormat.qrCode],
    detectionSpeed: DetectionSpeed.noDuplicates,
  );

  bool _checking = false;

  static const _sampleDataMatrix =
      '(01)05000158106123(21)D0HAXKCEAGCYX(91)EE10(92)4X9j3m6/fHiYDaBdHfDxq6HLpMEomyEzdx5doRPLnsc=';

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _handleCode(String code) async {
    if (_checking) return;
    setState(() => _checking = true);

    try {
      await _controller.stop();
      final api = await ApiClient.create();
      final result = await api.checkMarking(code: code);
      if (!mounted) return;
      Navigator.of(context).pushReplacement(
        MaterialPageRoute(builder: (_) => MarkingResultPage(result: result)),
      );
    } catch (e) {
      if (!mounted) return;
      setState(() => _checking = false);
      try {
        await _controller.start();
      } catch (_) {
        // Если камера недоступна, пользователь все равно должен увидеть ошибку.
      }
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Не удалось проверить код: $e')));
    }
  }

  void _onDetect(BarcodeCapture capture) {
    if (_checking) return;
    for (final barcode in capture.barcodes) {
      final value = barcode.rawValue?.trim();
      if (value != null && value.isNotEmpty) {
        _handleCode(value);
        break;
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFF9FE870),
        brightness: Brightness.dark,
      ),
      scaffoldBackgroundColor: const Color(0xFF080A0B),
    );

    return Theme(
      data: theme,
      child: Scaffold(
        body: Stack(
          children: [
            Positioned.fill(
              child: MobileScanner(
                controller: _controller,
                fit: BoxFit.cover,
                onDetect: _onDetect,
              ),
            ),
            const Positioned.fill(child: _ScannerOverlay()),
            SafeArea(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(16, 10, 16, 24),
                child: Column(
                  children: [
                    Row(
                      children: [
                        _CircleAction(
                          icon: Icons.arrow_back_rounded,
                          onTap: () => Navigator.of(context).pop(),
                        ),
                        const Spacer(),
                        _CircleAction(
                          icon: Icons.flash_on_rounded,
                          onTap: () {
                            _controller.toggleTorch();
                          },
                        ),
                      ],
                    ),
                    const Spacer(),
                    Container(
                      width: double.infinity,
                      padding: const EdgeInsets.all(18),
                      decoration: BoxDecoration(
                        color: const Color(0xFF111113).withValues(alpha: .92),
                        borderRadius: BorderRadius.circular(28),
                        border: Border.all(color: Colors.white12),
                        boxShadow: const [
                          BoxShadow(
                            color: Colors.black54,
                            blurRadius: 24,
                            offset: Offset(0, 12),
                          ),
                        ],
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Container(
                                width: 42,
                                height: 42,
                                decoration: BoxDecoration(
                                  color: const Color(
                                    0xFF9FE870,
                                  ).withValues(alpha: .16),
                                  borderRadius: BorderRadius.circular(14),
                                ),
                                child: const Icon(
                                  Icons.document_scanner_outlined,
                                  color: Color(0xFF9FE870),
                                ),
                              ),
                              const SizedBox(width: 12),
                              const Expanded(
                                child: Text(
                                  'Наведите камеру на квадратный DataMatrix-код',
                                  style: TextStyle(
                                    fontSize: 17,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 10),
                          Text(
                            _checking
                                ? 'Проверяем код через сервис маркировки...'
                                : 'Расположите код внутри рамки. Остальную часть экрана можно не выравнивать.',
                            style: const TextStyle(
                              color: Colors.white70,
                              height: 1.35,
                            ),
                          ),
                          const SizedBox(height: 16),
                          Row(
                            children: [
                              Expanded(
                                child: FilledButton.tonalIcon(
                                  onPressed: _checking
                                      ? null
                                      : () => _handleCode(_sampleDataMatrix),
                                  icon: const Icon(
                                    Icons.play_circle_outline_rounded,
                                  ),
                                  label: const Text('Проверить пример'),
                                  style: FilledButton.styleFrom(
                                    foregroundColor: const Color(0xFF9FE870),
                                    backgroundColor: const Color(
                                      0xFF9FE870,
                                    ).withValues(alpha: .12),
                                    padding: const EdgeInsets.symmetric(
                                      vertical: 14,
                                    ),
                                  ),
                                ),
                              ),
                              if (_checking) ...[
                                const SizedBox(width: 14),
                                const SizedBox(
                                  width: 24,
                                  height: 24,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                  ),
                                ),
                              ],
                            ],
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ScannerOverlay extends StatelessWidget {
  const _ScannerOverlay();

  @override
  Widget build(BuildContext context) {
    return CustomPaint(painter: _ScannerOverlayPainter());
  }
}

class _ScannerOverlayPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final scanSize = math.min(size.width * .72, 292.0);
    final center = Offset(size.width / 2, size.height * .43);
    final rect = Rect.fromCenter(
      center: center,
      width: scanSize,
      height: scanSize,
    );
    final radius = Radius.circular(scanSize * .1);
    final scanRRect = RRect.fromRectAndRadius(rect, radius);

    final overlayPath = Path()..addRect(Offset.zero & size);
    final cutoutPath = Path()..addRRect(scanRRect);
    final shadePath = Path.combine(
      PathOperation.difference,
      overlayPath,
      cutoutPath,
    );

    canvas.drawPath(
      shadePath,
      Paint()..color = Colors.black.withValues(alpha: .68),
    );

    final borderPaint = Paint()
      ..color = const Color(0xFF9FE870)
      ..strokeWidth = 4
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round;

    final glowPaint = Paint()
      ..color = const Color(0xFF9FE870).withValues(alpha: .22)
      ..strokeWidth = 12
      ..style = PaintingStyle.stroke
      ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 10);

    canvas.drawRRect(scanRRect, glowPaint);

    final corner = scanSize * .2;
    final left = rect.left;
    final right = rect.right;
    final top = rect.top;
    final bottom = rect.bottom;

    canvas.drawLine(Offset(left, top + corner), Offset(left, top), borderPaint);
    canvas.drawLine(Offset(left, top), Offset(left + corner, top), borderPaint);
    canvas.drawLine(
      Offset(right - corner, top),
      Offset(right, top),
      borderPaint,
    );
    canvas.drawLine(
      Offset(right, top),
      Offset(right, top + corner),
      borderPaint,
    );
    canvas.drawLine(
      Offset(left, bottom - corner),
      Offset(left, bottom),
      borderPaint,
    );
    canvas.drawLine(
      Offset(left, bottom),
      Offset(left + corner, bottom),
      borderPaint,
    );
    canvas.drawLine(
      Offset(right - corner, bottom),
      Offset(right, bottom),
      borderPaint,
    );
    canvas.drawLine(
      Offset(right, bottom),
      Offset(right, bottom - corner),
      borderPaint,
    );
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}

class _CircleAction extends StatelessWidget {
  final IconData icon;
  final VoidCallback onTap;

  const _CircleAction({required this.icon, required this.onTap});

  @override
  Widget build(BuildContext context) {
    return Material(
      color: const Color(0xFF111113).withValues(alpha: .82),
      shape: const CircleBorder(),
      child: InkWell(
        customBorder: const CircleBorder(),
        onTap: onTap,
        child: SizedBox(
          width: 46,
          height: 46,
          child: Icon(icon, color: Colors.white),
        ),
      ),
    );
  }
}
