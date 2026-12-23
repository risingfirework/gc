import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';

String _s(dynamic value) => value?.toString() ?? '';
int _i(dynamic value) =>
    value is num ? value.toInt() : int.tryParse(_s(value)) ?? 0;
bool _b(dynamic value) => value == true || _s(value).toLowerCase() == 'true';

class CBTAccessPackageOption {
  const CBTAccessPackageOption({
    required this.id,
    required this.name,
    required this.description,
    required this.price,
    required this.validityDays,
    required this.active,
    required this.totalStudentLimit,
    required this.dailyStudentLimit,
  });

  final String id;
  final String name;
  final String description;
  final int price;
  final int validityDays;
  final bool active;
  final int totalStudentLimit;
  final int dailyStudentLimit;

  factory CBTAccessPackageOption.fromJson(Map<String, dynamic> json) =>
      CBTAccessPackageOption(
        id: _s(json['id']),
        name: _s(json['name']),
        description: _s(json['description']),
        price: _i(json['price_amount']),
        validityDays: _i(json['validity_days']),
        active: _b(json['active']),
        totalStudentLimit: _i(json['total_student_limit']),
        dailyStudentLimit: _i(json['daily_student_limit']),
      );
}

class CBTPaymentItem {
  const CBTPaymentItem({
    required this.id,
    required this.amount,
    required this.status,
    required this.note,
    required this.createdAt,
    this.packageName,
    this.rejectionReason,
    this.paymentUrl,
  });

  final String id;
  final int amount;
  final String status;
  final String note;
  final DateTime createdAt;
  final String? packageName;
  final String? rejectionReason;
  final String? paymentUrl;

  factory CBTPaymentItem.fromJson(Map<String, dynamic> json) => CBTPaymentItem(
    id: _s(json['id']),
    amount: _i(json['amount']),
    status: _s(json['status']),
    note: _s(json['note']),
    createdAt:
        DateTime.tryParse(_s(json['created_at'])) ??
        DateTime.fromMillisecondsSinceEpoch(0),
    packageName: _s(json['package_name']).isEmpty
        ? null
        : _s(json['package_name']),
    rejectionReason: _s(json['rejection_reason']).isEmpty
        ? null
        : _s(json['rejection_reason']),
    paymentUrl: _s(json['payment_url']).isEmpty
        ? null
        : _s(json['payment_url']),
  );

  String get statusLabel => switch (status) {
    'pending' => 'Menunggu verifikasi',
    'approved' => 'Disetujui',
    'rejected' => 'Ditolak',
    _ => status,
  };
}

class CBTAccessInfo {
  const CBTAccessInfo({
    required this.canCreateCBT,
    required this.message,
    required this.paymentInstructions,
    required this.contactInfo,
    required this.accessMode,
    required this.paymentMode,
    required this.freeQuota,
    required this.freeQuotaUsed,
    required this.priceAmount,
    required this.validityDays,
    this.entitlementStatus = '',
    this.activeUntil,
    this.pending,
  });

  final bool canCreateCBT;
  final String message;
  final String paymentInstructions;
  final String contactInfo;
  final String accessMode;
  final String paymentMode;
  final int freeQuota;
  final int freeQuotaUsed;
  final int priceAmount;
  final int validityDays;
  final String entitlementStatus;
  final DateTime? activeUntil;
  final CBTPaymentItem? pending;

  factory CBTAccessInfo.fromJson(Map<String, dynamic> json) {
    final settings = json['settings'] as Map<String, dynamic>? ?? const {};
    final entitlement =
        json['entitlement'] as Map<String, dynamic>? ?? const {};
    final pendingPayment = json['pending_payment'];
    return CBTAccessInfo(
      canCreateCBT: _b(json['can_create_cbt']),
      message: _s(json['message']),
      paymentInstructions: _s(settings['payment_instructions']),
      contactInfo: _s(settings['contact_info']),
      accessMode: _s(settings['access_mode']),
      paymentMode: _s(settings['payment_mode']),
      freeQuota: _i(settings['free_quota']),
      freeQuotaUsed: _i(entitlement['free_quota_used']),
      priceAmount: _i(settings['price_amount']),
      validityDays: _i(settings['validity_days']),
      entitlementStatus: _s(entitlement['status']),
      activeUntil: entitlement['active_until'] == null
          ? null
          : DateTime.tryParse(_s(entitlement['active_until'])),
      pending: pendingPayment is Map<String, dynamic>
          ? CBTPaymentItem.fromJson(pendingPayment)
          : null,
    );
  }
}

class TeacherCBTAccessRepository {
  const TeacherCBTAccessRepository(this._api);
  final ApiClient _api;

  Future<CBTAccessInfo> status() async => CBTAccessInfo.fromJson(
    (await _api.get('/teacher/cbt-access'))['access'] as Map<String, dynamic>,
  );

  Future<List<CBTAccessPackageOption>> packages() async {
    final data = await _api.get('/teacher/cbt-access/packages');
    final items = data['items'];
    return (items is List ? items : const [])
        .map(
          (item) =>
              CBTAccessPackageOption.fromJson(item as Map<String, dynamic>),
        )
        .toList(growable: false);
  }

  Future<List<CBTPaymentItem>> payments() async {
    final data = await _api.get('/teacher/cbt-payments');
    final items = data['items'];
    return (items is List ? items : const [])
        .map((item) => CBTPaymentItem.fromJson(item as Map<String, dynamic>))
        .toList(growable: false);
  }

  /// Checkout QRIS/Xendit; mengembalikan payment + URL bayar bila tersedia.
  Future<Map<String, dynamic>> checkout(String packageId) async =>
      await _api.post('/teacher/cbt-access/checkout', {
        'package_id': packageId,
        'payment_method': 'qris',
      });

  /// Pengajuan pembayaran manual (transfer + bukti).
  Future<void> submitPayment({required String proofImage, String note = ''}) =>
      _api.post('/teacher/cbt-payments', {
        'proof_image': proofImage,
        'note': note,
      });
}

final teacherCBTAccessRepositoryProvider = Provider<TeacherCBTAccessRepository>(
  (ref) => TeacherCBTAccessRepository(ref.watch(apiClientProvider)),
);

String _rupiah(int value) =>
    'Rp ${value.toStringAsFixed(0).replaceAllMapped(RegExp(r'(\d)(?=(\d{3})+$)'), (m) => '${m[1]}.')}';

class TeacherCBTAccessScreen extends ConsumerStatefulWidget {
  const TeacherCBTAccessScreen({super.key, this.repository});

  final TeacherCBTAccessRepository? repository;

  @override
  ConsumerState<TeacherCBTAccessScreen> createState() =>
      _TeacherCBTAccessScreenState();
}

class _TeacherCBTAccessScreenState
    extends ConsumerState<TeacherCBTAccessScreen> {
  LoadState<CBTAccessInfo> _info = const LoadState(loading: true);
  LoadState<List<CBTAccessPackageOption>> _packages = const LoadState(
    loading: true,
  );
  LoadState<List<CBTPaymentItem>> _payments = const LoadState(loading: true);

  TeacherCBTAccessRepository get _repo =>
      widget.repository ?? ref.read(teacherCBTAccessRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _loadAll();
  }

  Future<void> _loadAll() async {
    setState(() {
      _info = LoadState(data: _info.data, loading: true);
      _packages = LoadState(data: _packages.data, loading: true);
      _payments = LoadState(data: _payments.data, loading: true);
    });
    try {
      final info = await _repo.status();
      if (mounted) setState(() => _info = LoadState.value(info));
    } on Object catch (error) {
      if (mounted) setState(() => _info = LoadState.failure(apiMessage(error)));
    }
    try {
      final packages = await _repo.packages();
      if (mounted) setState(() => _packages = LoadState.value(packages));
    } on Object {
      // Paket bersifat opsional (mode harga tunggal tidak punya paket).
      if (mounted) setState(() => _packages = LoadState.value(const []));
    }
    try {
      final payments = await _repo.payments();
      if (mounted) setState(() => _payments = LoadState.value(payments));
    } on Object catch (error) {
      if (mounted) {
        setState(() => _payments = LoadState.failure(apiMessage(error)));
      }
    }
  }

  Future<void> _payManual(CBTAccessInfo info) async {
    final proof = TextEditingController(text: info.contactInfo);
    final note = TextEditingController();
    final submitted = await openFormSheet(
      context,
      builder: (sheetContext) => _ManualPaymentForm(
        info: info,
        proof: proof,
        note: note,
        onSubmit: () async {
          if (proof.text.trim().isEmpty) {
            return 'Nomor rekening / tautan bukti pembayaran wajib diisi.';
          }
          try {
            await _repo.submitPayment(
              proofImage: proof.text.trim(),
              note: note.text.trim(),
            );
            return null;
          } on Object catch (error) {
            return apiMessage(error);
          }
        },
      ),
    );
    if (!mounted) return;
    if (submitted == true) {
      notify(context, 'Pengajuan pembayaran dikirim. Menunggu verifikasi.');
      await _loadAll();
    }
  }

  Future<void> _checkout(CBTAccessPackageOption option) async {
    final ok = await confirmDialog(
      context,
      'Beli "${option.name}" seharga ${_rupiah(option.price)} '
      'melalui pembayaran online?',
    );
    if (!ok) return;
    try {
      final data = await _repo.checkout(option.id);
      final payment = data['payment'] as Map<String, dynamic>?;
      final url = _s(data['payment_url']);
      if (!mounted) return;
      if (url.isEmpty) {
        notify(
          context,
          'Pesanan dibuat (${_s(payment?['status'])}). Selesaikan pembayaran '
          'di riwayat pesanan.',
        );
      } else {
        final uri = Uri.tryParse(url);
        if (uri != null && ['http', 'https'].contains(uri.scheme)) {
          await launchUrl(uri, mode: LaunchMode.externalApplication);
        }
      }
      await _loadAll();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) {
    final info = _info.data;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Akses CBT Guru'),
        actions: [
          IconButton(
            tooltip: 'Muat ulang',
            onPressed: _loadAll,
            icon: const Icon(Icons.refresh),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _loadAll,
        child: AsyncBody<CBTAccessInfo>(
          state: _info,
          retry: _loadAll,
          builder: (data) => ListView(
            physics: const AlwaysScrollableScrollPhysics(),
            padding: const EdgeInsets.all(16),
            children: [
              Card(
                child: ListTile(
                  leading: Icon(
                    data.canCreateCBT ? Icons.verified : Icons.lock_outline,
                    color: data.canCreateCBT ? Colors.green : Colors.orange,
                  ),
                  title: Text(
                    data.canCreateCBT
                        ? 'Akses CBT aktif'
                        : 'Akses CBT terbatas',
                  ),
                  subtitle: Text(
                    data.message.isEmpty
                        ? 'Status: ${data.entitlementStatus.isEmpty ? 'belum ada' : data.entitlementStatus}'
                        : data.message,
                  ),
                  isThreeLine: true,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                'Paket tersedia',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              AsyncBody<List<CBTAccessPackageOption>>(
                state: _packages,
                retry: _loadAll,
                emptyLabel: data.accessMode == 'free'
                    ? 'Akses gratis sedang aktif.'
                    : 'Tidak ada paket. Gunakan pembayaran manual.',
                builder: (options) => Column(
                  children: [
                    for (final option in options.where((o) => o.active))
                      Card(
                        child: ListTile(
                          title: Text(option.name),
                          subtitle: Text(
                            '${_rupiah(option.price)} · '
                            '${option.validityDays} hari\n'
                            '${option.description}',
                          ),
                          isThreeLine: true,
                          trailing: FilledButton(
                            onPressed: () => _checkout(option),
                            child: const Text('Beli'),
                          ),
                        ),
                      ),
                  ],
                ),
              ),
              if (info != null && info.paymentMode == 'manual')
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: OutlinedButton.icon(
                    onPressed: () => _payManual(info),
                    icon: const Icon(Icons.receipt_long_outlined),
                    label: const Text('Ajukan pembayaran manual'),
                  ),
                ),
              const SizedBox(height: 16),
              Text(
                'Riwayat pembayaran',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              AsyncBody<List<CBTPaymentItem>>(
                state: _payments,
                retry: _loadAll,
                emptyLabel: 'Belum ada pengajuan pembayaran.',
                builder: (items) => Column(
                  children: [
                    for (final item in items)
                      Card(
                        child: ListTile(
                          title: Text(
                            item.packageName == null
                                ? _rupiah(item.amount)
                                : '${item.packageName} · ${_rupiah(item.amount)}',
                          ),
                          subtitle: Text(
                            '${item.statusLabel}'
                            '${item.rejectionReason == null ? '' : ' — ${item.rejectionReason}'}\n'
                            '${item.createdAt.toLocal()}',
                          ),
                          isThreeLine: true,
                          trailing: item.paymentUrl == null
                              ? null
                              : IconButton(
                                  tooltip: 'Bayar',
                                  icon: const Icon(Icons.payments_outlined),
                                  onPressed: () async {
                                    final uri = Uri.tryParse(item.paymentUrl!);
                                    if (uri == null ||
                                        ![
                                          'http',
                                          'https',
                                        ].contains(uri.scheme)) {
                                      return;
                                    }
                                    await launchUrl(
                                      uri,
                                      mode: LaunchMode.externalApplication,
                                    );
                                  },
                                ),
                        ),
                      ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ManualPaymentForm extends StatefulWidget {
  const _ManualPaymentForm({
    required this.info,
    required this.proof,
    required this.note,
    required this.onSubmit,
  });

  final CBTAccessInfo info;
  final TextEditingController proof;
  final TextEditingController note;
  final Future<String?> Function() onSubmit;

  @override
  State<_ManualPaymentForm> createState() => _ManualPaymentFormState();
}

class _ManualPaymentFormState extends State<_ManualPaymentForm> {
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    widget.proof.dispose();
    widget.note.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final error = await widget.onSubmit();
    if (!mounted) return;
    if (error == null) {
      Navigator.pop(context, true);
      return;
    }
    setState(() {
      _saving = false;
      _error = error;
    });
  }

  @override
  Widget build(BuildContext context) => FormSheet(
    title: 'Ajukan pembayaran manual',
    error: _error,
    saving: _saving,
    onSubmit: _submit,
    children: [
      if (widget.info.paymentInstructions.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Text(
            widget.info.paymentInstructions,
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ),
      FormFieldInput(
        label: 'Bukti / rekening tujuan',
        controller: widget.proof,
        hint: 'No. rekening atau tautan bukti transfer',
      ),
      FormFieldInput(
        label: 'Catatan (opsional)',
        controller: widget.note,
        maxLines: 3,
      ),
    ],
  );
}
