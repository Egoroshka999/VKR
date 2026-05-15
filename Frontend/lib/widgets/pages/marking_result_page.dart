import 'package:flutter/material.dart';
import 'package:frontend/data/api_client.dart';

class MarkingResultPage extends StatelessWidget {
  final MarkingCheckResultDto result;

  const MarkingResultPage({super.key, required this.result});

  @override
  Widget build(BuildContext context) {
    final accent = result.saleAllowed
        ? const Color(0xFF9FE870)
        : const Color(0xFFFF6B6B);
    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(
        seedColor: accent,
        brightness: Brightness.dark,
      ),
      scaffoldBackgroundColor: const Color(0xFF111113),
      cardTheme: CardThemeData(
        color: const Color(0xFF1A1C1E),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(22)),
        elevation: 0,
      ),
    );

    return Theme(
      data: theme,
      child: Scaffold(
        appBar: AppBar(
          title: const Text('Проверка маркировки'),
          backgroundColor: const Color(0xFF111113),
          surfaceTintColor: Colors.transparent,
        ),
        body: SafeArea(
          child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 24),
            children: [
              _ProductHeader(result: result, accent: accent),
              const SizedBox(height: 14),
              _InfoCard(
                title: result.expiryTitle,
                icon: Icons.event_available_rounded,
                accent: accent,
                children: [
                  Text(
                    result.expiryDate,
                    style: const TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 14),
              _InfoCard(
                title: 'Показания к применению',
                icon: Icons.medical_information_outlined,
                accent: const Color(0xFF9FE870),
                children: [
                  ...result.indications.map(
                    (item) => Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Text(
                            '• ',
                            style: TextStyle(color: Color(0xFF9FE870)),
                          ),
                          Expanded(
                            child: Text(
                              item,
                              style: TextStyle(
                                color: Colors.white.withValues(alpha: .78),
                                height: 1.3,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 6),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: FilledButton.tonal(
                      onPressed: () {},
                      style: FilledButton.styleFrom(
                        foregroundColor: const Color(0xFF9FE870),
                        backgroundColor: const Color(
                          0xFF9FE870,
                        ).withValues(alpha: .12),
                      ),
                      child: const Text('Полная инструкция'),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 14),
              _InfoCard(
                title: 'Сведения о товаре',
                icon: Icons.inventory_2_outlined,
                accent: const Color(0xFFFFB86B),
                children: [
                  _SummaryRow(
                    label: 'Международное наименование',
                    value: result.internationalName,
                  ),
                  _SummaryRow(label: 'Описание', value: result.description),
                  _SummaryRow(
                    label: 'Внутри упаковки',
                    value: result.packageInfo,
                    last: true,
                  ),
                ],
              ),
              if (result.details.isNotEmpty) ...[
                const SizedBox(height: 14),
                _InfoCard(
                  title: 'Дополнительная информация',
                  icon: Icons.fact_check_outlined,
                  accent: const Color(0xFF7AB7FF),
                  children: [
                    ...result.details.map(
                      (detail) => _SummaryRow(
                        label: detail.label,
                        value: detail.value,
                        last: detail == result.details.last,
                      ),
                    ),
                  ],
                ),
              ],
              const SizedBox(height: 14),
              Text(
                'Данные получены текущим REST-вызовом сервиса «Честный ЗНАК» и не сохраняются в приложении.',
                style: theme.textTheme.bodySmall?.copyWith(
                  color: Colors.white38,
                  height: 1.35,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ProductHeader extends StatelessWidget {
  final MarkingCheckResultDto result;
  final Color accent;

  const _ProductHeader({required this.result, required this.accent});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [const Color(0xFF1A1C1E), accent.withValues(alpha: .13)],
        ),
        borderRadius: BorderRadius.circular(28),
        border: Border.all(color: accent.withValues(alpha: .22)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            result.productName,
            style: const TextStyle(
              fontSize: 28,
              fontWeight: FontWeight.w800,
              height: 1.05,
            ),
          ),
          const SizedBox(height: 16),
          _StatusPanel(result: result, accent: accent),
          const SizedBox(height: 16),
          _MetaRow(
            icon: Icons.public_rounded,
            label: 'Страна',
            value: result.country,
          ),
          _MetaRow(
            icon: Icons.business_rounded,
            label: 'Компания',
            value: result.manufacturer,
          ),
          _MetaRow(
            icon: Icons.category_outlined,
            label: 'Категория',
            value: result.category,
            last: true,
          ),
        ],
      ),
    );
  }
}

class _StatusPanel extends StatelessWidget {
  final MarkingCheckResultDto result;
  final Color accent;

  const _StatusPanel({required this.result, required this.accent});

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: accent.withValues(alpha: .12),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: accent.withValues(alpha: .35)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                result.saleAllowed
                    ? Icons.verified_rounded
                    : Icons.report_problem_rounded,
                color: accent,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  result.statusTitle,
                  style: TextStyle(
                    color: accent,
                    fontSize: 18,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          if (result.saleAllowed && result.checks.isNotEmpty)
            ...result.checks.map(
              (check) => Padding(
                padding: const EdgeInsets.only(bottom: 6),
                child: Row(
                  children: [
                    Icon(Icons.check_rounded, color: accent, size: 20),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        check,
                        style: TextStyle(
                          color: Colors.white.withValues(alpha: .82),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            )
          else
            Text(
              result.statusMessage,
              style: TextStyle(
                color: Colors.white.withValues(alpha: .82),
                height: 1.35,
              ),
            ),
        ],
      ),
    );
  }
}

class _InfoCard extends StatelessWidget {
  final String title;
  final IconData icon;
  final Color accent;
  final List<Widget> children;

  const _InfoCard({
    required this.title,
    required this.icon,
    required this.accent,
    required this.children,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Container(
                  width: 38,
                  height: 38,
                  decoration: BoxDecoration(
                    color: accent.withValues(alpha: .13),
                    borderRadius: BorderRadius.circular(13),
                  ),
                  child: Icon(icon, color: accent, size: 21),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    title,
                    style: const TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
            ...children,
          ],
        ),
      ),
    );
  }
}

class _MetaRow extends StatelessWidget {
  final IconData icon;
  final String label;
  final String value;
  final bool last;

  const _MetaRow({
    required this.icon,
    required this.label,
    required this.value,
    this.last = false,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.only(bottom: last ? 0 : 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: 20, color: Colors.white54),
          const SizedBox(width: 10),
          SizedBox(
            width: 86,
            child: Text(label, style: const TextStyle(color: Colors.white54)),
          ),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(
                color: Colors.white,
                fontWeight: FontWeight.w600,
                height: 1.25,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _SummaryRow extends StatelessWidget {
  final String label;
  final String value;
  final bool last;

  const _SummaryRow({
    required this.label,
    required this.value,
    this.last = false,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.only(bottom: last ? 0 : 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: const TextStyle(color: Colors.white54, fontSize: 13),
          ),
          const SizedBox(height: 4),
          Text(
            value,
            style: const TextStyle(
              color: Colors.white,
              fontSize: 16,
              fontWeight: FontWeight.w700,
            ),
          ),
        ],
      ),
    );
  }
}
