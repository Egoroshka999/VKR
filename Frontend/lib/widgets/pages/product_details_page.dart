import 'package:flutter/material.dart';
import 'package:frontend/core/favorites_scope.dart';
import 'package:frontend/data/api_client.dart';

class ProductDetailsPage extends StatefulWidget {
  final int productId;
  final ProductDto? initialProduct;

  const ProductDetailsPage({
    super.key,
    required this.productId,
    this.initialProduct,
  });

  @override
  State<ProductDetailsPage> createState() => _ProductDetailsPageState();
}

class _ProductDetailsPageState extends State<ProductDetailsPage> {
  ApiClient? _api;
  ProductDto? _product;
  bool _loading = true;
  String? _error;
  bool _favoriteBusy = false;

  @override
  void initState() {
    super.initState();
    _product = widget.initialProduct;
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });

    try {
      _api ??= await ApiClient.create();
      final loaded = await _api!.getProductById(widget.productId);
      if (!mounted) return;
      setState(() => _product = loaded);
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _toggleFavorite() async {
    final controller = FavoritesScope.read(context);
    final product = _product;
    if (controller == null || product?.id == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Не удалось изменить избранное')),
      );
      return;
    }

    setState(() => _favoriteBusy = true);
    try {
      await controller.toggle(product!);
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Ошибка: $e')),
        );
      }
    } finally {
      if (mounted) setState(() => _favoriteBusy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context).copyWith(
      colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFFFF8C00), brightness: Brightness.dark),
      scaffoldBackgroundColor: const Color(0xFF111113),
      cardTheme: CardThemeData(
        color: const Color(0xFF1A1C1E),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        elevation: 0,
      ),
    );

    final product = _product;
    final favorites = FavoritesScope.watch(context);
    final isFavorite = favorites?.isFavorite(product?.id) ?? false;

    return Theme(
      data: theme,
      child: Scaffold(
        appBar: AppBar(
          title: Text(product?.name ?? 'Товар'),
          backgroundColor: const Color(0xFF111113),
          elevation: 0,
          actions: [
            if (product != null)
              Padding(
                padding: const EdgeInsets.only(right: 4),
                child: IconButton(
                  onPressed: _favoriteBusy ? null : _toggleFavorite,
                  icon: _favoriteBusy
                      ? const SizedBox(
                          height: 20,
                          width: 20,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : Icon(
                          isFavorite ? Icons.favorite : Icons.favorite_border,
                          color: isFavorite ? Colors.red : Colors.white,
                        ),
                ),
              ),
          ],
        ),
        body: _buildBody(theme, product),
      ),
    );
  }

  Widget _buildBody(ThemeData theme, ProductDto? product) {
    if (_loading && product == null) {
      return const Center(child: CircularProgressIndicator());
    }

    if (_error != null && product == null) {
      return _ErrorState(message: _error!, onRetry: _load);
    }

    if (product == null) {
      return _ErrorState(message: 'Данные недоступны', onRetry: _load);
    }

    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (_loading) ...[
            const LinearProgressIndicator(minHeight: 2),
            const SizedBox(height: 12),
          ],
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Text(
                _error!,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
          _buildImage(product),
          const SizedBox(height: 16),
          Text(
            product.name,
            style: theme.textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              _buildChip(product.category, theme.colorScheme.primary),
              _buildPrescriptionChip(product.requiresPrescription, theme),
            ],
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('Описание', style: theme.textTheme.titleMedium),
                  const SizedBox(height: 8),
                  Text(
                    product.description,
                    style: theme.textTheme.bodyMedium?.copyWith(color: Colors.white70, height: 1.4),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildImage(ProductDto product) {
    final url = product.imageUrl.trim();
    return AspectRatio(
      aspectRatio: 1.1,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(16),
        child: Container(
          color: const Color(0xFF1A1C1E),
          child: url.isEmpty
              ? const Center(
                  child: Icon(Icons.medical_services_outlined, size: 72, color: Colors.grey),
                )
              : Image.network(
                  url,
                  fit: BoxFit.cover,
                  errorBuilder: (_, __, ___) => const Center(
                    child: Icon(Icons.medical_services_outlined, size: 72, color: Colors.grey),
                  ),
                ),
        ),
      ),
    );
  }

  Widget _buildChip(String text, Color color) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: color.withOpacity(.12),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color.withOpacity(.3)),
      ),
      child: Text(
        text,
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }

  Widget _buildPrescriptionChip(bool requiresPrescription, ThemeData theme) {
    final color = requiresPrescription ? theme.colorScheme.error : Colors.green;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: color.withOpacity(.12),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: color.withOpacity(.3)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            requiresPrescription ? Icons.assignment_turned_in_outlined : Icons.check_circle_outline,
            color: color,
            size: 18,
          ),
          const SizedBox(width: 6),
          Text(
            requiresPrescription ? 'Требует рецепт' : 'Без рецепта',
            style: theme.textTheme.labelMedium?.copyWith(
              color: color,
              fontWeight: FontWeight.w600,
            ),
          ),
        ],
      ),
    );
  }
}

class _ErrorState extends StatelessWidget {
  final String message;
  final VoidCallback onRetry;

  const _ErrorState({required this.message, required this.onRetry});

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.error_outline, color: Colors.redAccent, size: 48),
            const SizedBox(height: 12),
            Text(
              message,
              textAlign: TextAlign.center,
              style: const TextStyle(color: Colors.white70),
            ),
            const SizedBox(height: 12),
            OutlinedButton.icon(
              onPressed: onRetry,
              icon: const Icon(Icons.refresh),
              label: const Text('Попробовать снова'),
            ),
          ],
        ),
      ),
    );
  }
}
