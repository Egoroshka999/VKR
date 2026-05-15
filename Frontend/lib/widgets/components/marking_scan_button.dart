import 'package:flutter/material.dart';
import 'package:frontend/widgets/pages/marking_scanner_page.dart';

class MarkingScanButton extends StatelessWidget {
  final Color accentColor;

  const MarkingScanButton({
    super.key,
    this.accentColor = const Color(0xFFFF8C00),
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 52,
      height: 52,
      child: IconButton(
        tooltip: 'Проверить маркировку',
        onPressed: () {
          Navigator.of(
            context,
          ).push(MaterialPageRoute(builder: (_) => const MarkingScannerPage()));
        },
        style: IconButton.styleFrom(
          backgroundColor: accentColor.withValues(alpha: .14),
          foregroundColor: accentColor,
          side: BorderSide(color: accentColor.withValues(alpha: .34)),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(16),
          ),
        ),
        icon: const Icon(Icons.qr_code_scanner_rounded),
      ),
    );
  }
}
