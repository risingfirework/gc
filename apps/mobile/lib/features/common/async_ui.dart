import 'package:flutter/material.dart';

import '../../core/network/api_client.dart';

/// State loader seragam untuk seluruh layar sekolah/guru.
class LoadState<T> {
  const LoadState({this.data, this.error, this.loading = false});
  final T? data;
  final String? error;
  final bool loading;

  LoadState.busy() : this(loading: true);
  LoadState.value(T value) : this(data: value);
  LoadState.failure(String message) : this(error: message);
}

class AsyncBody<T> extends StatelessWidget {
  const AsyncBody({
    super.key,
    required this.state,
    required this.retry,
    required this.builder,
    this.emptyLabel = 'Belum ada data.',
  });

  final LoadState<T> state;
  final Future<void> Function() retry;
  final Widget Function(T data) builder;
  final String emptyLabel;

  @override
  Widget build(BuildContext context) {
    if (state.loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (state.error != null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.all(24),
              child: Text(
                state.error!,
                textAlign: TextAlign.center,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
            FilledButton.tonal(
              onPressed: retry,
              child: const Text('Coba lagi'),
            ),
          ],
        ),
      );
    }
    final data = state.data;
    if (data == null) return const SizedBox.shrink();
    if (data is List && data.isEmpty) {
      return Center(child: Text(emptyLabel));
    }
    return builder(data);
  }
}

void notify(BuildContext context, String message) =>
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(message)));

Future<bool> confirmDialog(BuildContext context, String message) async =>
    await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        content: Text(message),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Batal'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Ya'),
          ),
        ],
      ),
    ) ??
    false;

class FormFieldInput extends StatelessWidget {
  const FormFieldInput({
    super.key,
    required this.label,
    required this.controller,
    this.keyboard,
    this.maxLines = 1,
    this.hint,
  });

  final String label;
  final TextEditingController controller;
  final TextInputType? keyboard;
  final int maxLines;
  final String? hint;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 6),
    child: TextField(
      controller: controller,
      keyboardType: keyboard,
      maxLines: maxLines,
      decoration: InputDecoration(labelText: label, hintText: hint),
    ),
  );
}

/// Sheet form standar: judul, pesan error, isi, dan tombol simpan.
class FormSheet extends StatelessWidget {
  const FormSheet({
    super.key,
    required this.title,
    required this.error,
    required this.saving,
    required this.children,
    this.onSubmit,
    this.submitLabel = 'Simpan',
  });

  final String title;
  final String? error;
  final bool saving;
  final List<Widget> children;
  final VoidCallback? onSubmit;
  final String submitLabel;

  @override
  Widget build(BuildContext context) => SafeArea(
    child: SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(title, style: Theme.of(context).textTheme.titleLarge),
          if (error != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                error!,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
          const SizedBox(height: 8),
          ...children,
          if (onSubmit != null) ...[
            const SizedBox(height: 12),
            FilledButton(
              onPressed: saving ? null : onSubmit,
              child: Text(saving ? 'Menyimpan...' : submitLabel),
            ),
          ],
        ],
      ),
    ),
  );
}

/// Membuka bottom sheet yang tingginya mengikuti keyboard dan konten panjang.
Future<bool?> openFormSheet(
  BuildContext context, {
  required Widget Function(BuildContext sheetContext) builder,
  bool tall = false,
}) => showModalBottomSheet<bool>(
  context: context,
  isScrollControlled: true,
  builder: (sheetContext) => SizedBox(
    height: tall ? MediaQuery.sizeOf(sheetContext).height * 0.9 : null,
    child: Padding(
      padding: EdgeInsets.only(
        bottom: MediaQuery.of(sheetContext).viewInsets.bottom,
      ),
      child: builder(sheetContext),
    ),
  ),
);

String apiMessage(Object error) =>
    error is ApiFailure ? error.message : 'Permintaan gagal.';
