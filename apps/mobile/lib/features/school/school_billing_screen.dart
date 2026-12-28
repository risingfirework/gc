import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../common/async_ui.dart';
import 'school_billing_repository.dart';

String _rupiah(int value) =>
    'Rp ${value.toStringAsFixed(0).replaceAllMapped(RegExp(r'(\d)(?=(\d{3})+$)'), (m) => '${m[1]}.')}';

/// Langganan sekolah: status, paket, checkout, dan riwayat order (operator).
class SchoolBillingScreen extends ConsumerStatefulWidget {
  const SchoolBillingScreen({super.key, required this.schoolId});

  final String schoolId;

  @override
  ConsumerState<SchoolBillingScreen> createState() =>
      _SchoolBillingScreenState();
}

class _SchoolBillingScreenState extends ConsumerState<SchoolBillingScreen> {
  LoadState<SchoolBillingStatus> _status = const LoadState(loading: true);
  LoadState<List<SchoolPackage>> _packages = const LoadState(loading: true);
  LoadState<List<SchoolBillingOrder>> _orders = const LoadState(loading: true);

  SchoolBillingRepository get _repo =>
      ref.read(schoolBillingRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _loadAll();
  }

  Future<void> _loadAll() async {
    setState(() {
      _status = LoadState<SchoolBillingStatus>.busy();
      _packages = LoadState<List<SchoolPackage>>.busy();
      _orders = LoadState<List<SchoolBillingOrder>>.busy();
    });
    try {
      final status = await _repo.status(widget.schoolId);
      if (!mounted) return;
      setState(() => _status = LoadState<SchoolBillingStatus>.value(status));
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _status = LoadState<SchoolBillingStatus>.failure(apiMessage(error)),
      );
    }
    try {
      final packages = await _repo.packages();
      if (!mounted) return;
      setState(
        () => _packages = LoadState<List<SchoolPackage>>.value(packages),
      );
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _packages = LoadState<List<SchoolPackage>>.failure(
          apiMessage(error),
        ),
      );
    }
    try {
      final orders = await _repo.orders(widget.schoolId);
      if (!mounted) return;
      setState(
        () => _orders = LoadState<List<SchoolBillingOrder>>.value(orders),
      );
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _orders = LoadState<List<SchoolBillingOrder>>.failure(
          apiMessage(error),
        ),
      );
    }
  }

  Future<void> _checkout(SchoolPackage package) async {
    final ok = await confirmDialog(
      context,
      'Beli "${package.name}" seharga ${_rupiah(package.priceAmount)} '
      '(${package.validityDays} hari)?',
    );
    if (!ok) return;
    try {
      final order = await _repo.checkout(widget.schoolId, package.id);
      if (!mounted) return;
      await _loadAll();
      if (!mounted) return;
      if (order.paymentUrl.isEmpty) {
        notify(context, 'Pesanan dibuat. Selesaikan pembayaran di riwayat.');
      } else {
        _showPayment(order);
      }
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  void _showPayment(SchoolBillingOrder order) {
    showDialog<void>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(
          order.invoiceNumber.isEmpty
              ? 'Pembayaran'
              : 'Invoice ${order.invoiceNumber}',
        ),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Total ${_rupiah(order.amount)} · status ${order.status}'),
            const SizedBox(height: 8),
            SelectableText(order.paymentUrl),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () async {
              await Clipboard.setData(ClipboardData(text: order.paymentUrl));
              if (dialogContext.mounted) Navigator.pop(dialogContext);
            },
            child: const Text('Salin tautan'),
          ),
          FilledButton(
            onPressed: () async {
              final uri = Uri.tryParse(order.paymentUrl);
              if (uri != null && ['http', 'https'].contains(uri.scheme)) {
                await launchUrl(uri, mode: LaunchMode.externalApplication);
              }
              if (dialogContext.mounted) Navigator.pop(dialogContext);
            },
            child: const Text('Buka'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Langganan Sekolah')),
    body: RefreshIndicator(
      onRefresh: _loadAll,
      child: ListView(
        physics: const AlwaysScrollableScrollPhysics(),
        padding: const EdgeInsets.all(16),
        children: [
          AsyncBody<SchoolBillingStatus>(
            state: _status,
            retry: _loadAll,
            builder: (status) => Card(
              child: ListTile(
                leading: Icon(
                  status.active ? Icons.verified : Icons.lock_outline,
                  color: status.active ? Colors.green : Colors.orange,
                ),
                title: Text(
                  status.planName.isEmpty ? 'Tanpa paket' : status.planName,
                ),
                subtitle: Text(
                  'Siswa ${status.students}/${status.studentLimit} · '
                  'Guru ${status.teachers}/${status.teacherLimit}\n'
                  'Berlaku s/d ${status.expiresAt.isEmpty ? '-' : status.expiresAt}',
                ),
                isThreeLine: true,
              ),
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Paket tersedia',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          AsyncBody<List<SchoolPackage>>(
            state: _packages,
            retry: _loadAll,
            emptyLabel: 'Belum ada paket langganan.',
            builder: (items) => Column(
              children: [
                for (final package in items.where((item) => item.active))
                  Card(
                    child: ListTile(
                      title: Text(package.name),
                      subtitle: Text(
                        '${_rupiah(package.priceAmount)} · '
                        '${package.validityDays} hari\n'
                        '${package.description}',
                      ),
                      isThreeLine: true,
                      trailing: FilledButton(
                        onPressed: () => _checkout(package),
                        child: const Text('Beli'),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Text(
            'Riwayat pesanan',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          AsyncBody<List<SchoolBillingOrder>>(
            state: _orders,
            retry: _loadAll,
            emptyLabel: 'Belum ada pesanan.',
            builder: (items) => Column(
              children: [
                for (final order in items)
                  Card(
                    child: ListTile(
                      title: Text(
                        '${order.packageName} · ${_rupiah(order.amount)}',
                      ),
                      subtitle: Text(
                        '${order.invoiceNumber.isEmpty ? order.id : order.invoiceNumber}'
                        ' · ${order.status}\n${order.createdAt}',
                      ),
                      isThreeLine: true,
                      trailing: order.canPay
                          ? IconButton(
                              tooltip: 'Bayar',
                              icon: const Icon(Icons.payments_outlined),
                              onPressed: () => _showPayment(order),
                            )
                          : null,
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    ),
  );
}
