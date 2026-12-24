import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../common/async_ui.dart';
import '../school/school_admin_screens.dart'
    show InlineFormSheet, FormFieldSpec;
import 'platform_repository.dart';

String _rupiah(int value) =>
    'Rp ${value.toStringAsFixed(0).replaceAllMapped(RegExp(r'(\d)(?=(\d{3})+$)'), (m) => '${m[1]}.')}';

/// Beranda admin platform: ringkasan + pintasan menu yang sesuai peran.
class PlatformAdminScreen extends ConsumerStatefulWidget {
  const PlatformAdminScreen({super.key, this.role = 'admin', this.repository});

  final String role;
  final PlatformAdminRepository? repository;

  @override
  ConsumerState<PlatformAdminScreen> createState() =>
      _PlatformAdminScreenState();
}

class _PlatformAdminScreenState extends ConsumerState<PlatformAdminScreen> {
  LoadState<PlatformOverview> _state = const LoadState(loading: true);

  PlatformAdminRepository get _repo =>
      widget.repository ?? ref.read(platformAdminRepositoryProvider);

  bool get canContent => widget.role == 'owner' || widget.role == 'admin';
  bool get canVerify => canContent;
  bool get canFinance =>
      widget.role == 'owner' ||
      widget.role == 'finance' ||
      widget.role == 'admin';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final info = await _repo.dashboard();
      if (!mounted) return;
      setState(() => _state = LoadState.value(info));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Widget _stat(String label, String value) => Expanded(
    child: Card(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 14, horizontal: 8),
        child: Column(
          children: [
            Text(
              value,
              style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 4),
            Text(
              label,
              textAlign: TextAlign.center,
              style: const TextStyle(fontSize: 12),
            ),
          ],
        ),
      ),
    ),
  );

  void _open(Widget screen) =>
      Navigator.push(context, MaterialPageRoute<void>(builder: (_) => screen));

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Admin Platform'),
      actions: [
        IconButton(
          tooltip: 'Muat ulang',
          onPressed: _load,
          icon: const Icon(Icons.refresh),
        ),
      ],
    ),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<PlatformOverview>(
        state: _state,
        retry: _load,
        builder: (o) => ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(16),
          children: [
            Row(
              children: [
                _stat('Pengguna', '${o.totalUsers}'),
                _stat('Siswa', '${o.totalStudents}'),
              ],
            ),
            Row(
              children: [
                _stat('Paket', '${o.totalPackages}'),
                _stat('Ujian', '${o.totalExams}'),
              ],
            ),
            Row(
              children: [
                _stat('Transaksi', '${o.totalTransactions}'),
                _stat('Lunas', '${o.paidTransactions}'),
              ],
            ),
            const SizedBox(height: 16),
            if (canVerify)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.verified_user_outlined),
                  title: const Text('Verifikasi guru'),
                  subtitle: const Text('Setujui / tolak pendaftaran guru'),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => _open(
                    TeacherVerificationAdminScreen(
                      repository: widget.repository,
                    ),
                  ),
                ),
              ),
            if (canFinance)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.receipt_long_outlined),
                  title: const Text('Verifikasi bayar CBT'),
                  subtitle: const Text('Bukti pembayaran akses guru'),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => _open(
                    CBTPaymentAdminScreen(repository: widget.repository),
                  ),
                ),
              ),
            if (canContent)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.account_balance_outlined),
                  title: const Text('Langganan sekolah'),
                  subtitle: const Text('Paket, kapasitas, status tenant'),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => _open(
                    SchoolSubscriptionAdminScreen(
                      repository: widget.repository,
                    ),
                  ),
                ),
              ),
            const Padding(
              padding: EdgeInsets.only(top: 12),
              child: Text(
                'Manajemen konten (paket, soal, master), keuangan penuh, dan '
                'pengaturan situs tersedia di web.',
                style: TextStyle(fontSize: 12),
              ),
            ),
          ],
        ),
      ),
    ),
  );
}

/// Antarmuka verifikasi pendaftaran guru.
class TeacherVerificationAdminScreen extends ConsumerStatefulWidget {
  const TeacherVerificationAdminScreen({super.key, this.repository});
  final PlatformAdminRepository? repository;

  @override
  ConsumerState<TeacherVerificationAdminScreen> createState() =>
      _TeacherVerificationAdminScreenState();
}

class _TeacherVerificationAdminScreenState
    extends ConsumerState<TeacherVerificationAdminScreen> {
  LoadState<List<TeacherVerificationRow>> _state = const LoadState(
    loading: true,
  );
  String _filter = 'pending';

  PlatformAdminRepository get _repo =>
      widget.repository ?? ref.read(platformAdminRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await _repo.teacherVerifications(_filter);
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _approve(TeacherVerificationRow row) async {
    if (!await confirmDialog(context, 'Setujui pendaftaran ${row.name}?')) {
      return;
    }
    try {
      await _repo.approveTeacher(row.id);
      if (mounted) notify(context, 'Guru disetujui.');
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  Future<void> _reject(TeacherVerificationRow row) async {
    final reason = await showDialog<String>(
      context: context,
      builder: (context) => const _ReasonDialog(title: 'Alasan menolak'),
    );
    if (reason == null) return;
    try {
      await _repo.rejectTeacher(row.id, reason);
      if (mounted) notify(context, 'Pendaftaran ditolak.');
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Verifikasi Guru')),
    body: Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
          child: SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'pending', label: Text('Menunggu')),
              ButtonSegment(value: 'rejected', label: Text('Ditolak')),
              ButtonSegment(value: '', label: Text('Semua')),
            ],
            selected: {_filter},
            onSelectionChanged: (v) {
              setState(() => _filter = v.first);
              _load();
            },
          ),
        ),
        Expanded(
          child: RefreshIndicator(
            onRefresh: _load,
            child: AsyncBody<List<TeacherVerificationRow>>(
              state: _state,
              retry: _load,
              emptyLabel: 'Tidak ada guru pada status ini.',
              builder: (rows) => ListView.builder(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.all(12),
                itemCount: rows.length,
                itemBuilder: (context, index) {
                  final row = rows[index];
                  return Card(
                    margin: const EdgeInsets.only(bottom: 8),
                    child: ListTile(
                      title: Text(row.name),
                      subtitle: Text(
                        '${row.email}\nJenjang ${row.schoolLevel} · SIMPKB '
                        '${row.simpkbStatus}${row.hasAppeal ? ' · ada sanggahan' : ''}'
                        '${row.rejectionReason.isEmpty ? '' : '\nAlasan: ${row.rejectionReason}'}',
                      ),
                      isThreeLine: true,
                      trailing: _filter != 'pending' && row.status != 'pending'
                          ? Text(row.statusLabel)
                          : Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                IconButton(
                                  tooltip: 'Setujui',
                                  icon: const Icon(Icons.check_circle_outline),
                                  onPressed: () => _approve(row),
                                ),
                                IconButton(
                                  tooltip: 'Tolak',
                                  color: Colors.redAccent,
                                  icon: const Icon(Icons.cancel_outlined),
                                  onPressed: () => _reject(row),
                                ),
                              ],
                            ),
                    ),
                  );
                },
              ),
            ),
          ),
        ),
      ],
    ),
  );
}

/// Antarmuka verifikasi pembayaran akses CBT guru.
class CBTPaymentAdminScreen extends ConsumerStatefulWidget {
  const CBTPaymentAdminScreen({super.key, this.repository});
  final PlatformAdminRepository? repository;

  @override
  ConsumerState<CBTPaymentAdminScreen> createState() =>
      _CBTPaymentAdminScreenState();
}

class _CBTPaymentAdminScreenState extends ConsumerState<CBTPaymentAdminScreen> {
  LoadState<List<CBTAdminPayment>> _state = const LoadState(loading: true);
  String _filter = 'pending';

  PlatformAdminRepository get _repo =>
      widget.repository ?? ref.read(platformAdminRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await _repo.cbtPayments(_filter);
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _approve(CBTAdminPayment row) async {
    if (!await confirmDialog(
      context,
      'Setujui pembayaran ${_rupiah(row.amount)} dari '
      '${row.userName.isEmpty ? row.userEmail : row.userName}?',
    )) {
      return;
    }
    try {
      await _repo.approveCBTPayment(row.id);
      if (mounted) notify(context, 'Pembayaran disetujui.');
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  Future<void> _reject(CBTAdminPayment row) async {
    final reason = await showDialog<String>(
      context: context,
      builder: (context) => const _ReasonDialog(title: 'Alasan menolak'),
    );
    if (reason == null) return;
    try {
      await _repo.rejectCBTPayment(row.id, reason);
      if (mounted) notify(context, 'Pembayaran ditolak.');
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Bayar Akses CBT')),
    body: Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
          child: SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'pending', label: Text('Menunggu')),
              ButtonSegment(value: 'approved', label: Text('Disetujui')),
              ButtonSegment(value: '', label: Text('Semua')),
            ],
            selected: {_filter},
            onSelectionChanged: (v) {
              setState(() => _filter = v.first);
              _load();
            },
          ),
        ),
        Expanded(
          child: RefreshIndicator(
            onRefresh: _load,
            child: AsyncBody<List<CBTAdminPayment>>(
              state: _state,
              retry: _load,
              emptyLabel: 'Tidak ada pembayaran pada status ini.',
              builder: (rows) => ListView.builder(
                physics: const AlwaysScrollableScrollPhysics(),
                padding: const EdgeInsets.all(12),
                itemCount: rows.length,
                itemBuilder: (context, index) {
                  final row = rows[index];
                  return Card(
                    margin: const EdgeInsets.only(bottom: 8),
                    child: ListTile(
                      title: Text(
                        '${row.userName.isEmpty ? row.userEmail : row.userName} · '
                        '${_rupiah(row.amount)}',
                      ),
                      subtitle: Text(
                        '${row.packageName.isEmpty ? 'Akses CBT' : row.packageName}'
                        ' · ${row.statusLabel}'
                        '${row.note.isEmpty ? '' : '\nCatatan: ${row.note}'}'
                        '${row.rejectionReason.isEmpty ? '' : '\nAlasan: ${row.rejectionReason}'}',
                      ),
                      isThreeLine: true,
                      trailing: _filter != 'pending' && row.status != 'pending'
                          ? null
                          : Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                IconButton(
                                  tooltip: 'Setujui',
                                  icon: const Icon(Icons.check_circle_outline),
                                  onPressed: () => _approve(row),
                                ),
                                IconButton(
                                  tooltip: 'Tolak',
                                  color: Colors.redAccent,
                                  icon: const Icon(Icons.cancel_outlined),
                                  onPressed: () => _reject(row),
                                ),
                              ],
                            ),
                    ),
                  );
                },
              ),
            ),
          ),
        ),
      ],
    ),
  );
}

/// Kelola langganan & status sekolah tenant.
class SchoolSubscriptionAdminScreen extends ConsumerStatefulWidget {
  const SchoolSubscriptionAdminScreen({super.key, this.repository});
  final PlatformAdminRepository? repository;

  @override
  ConsumerState<SchoolSubscriptionAdminScreen> createState() =>
      _SchoolSubscriptionAdminScreenState();
}

class _SchoolSubscriptionAdminScreenState
    extends ConsumerState<SchoolSubscriptionAdminScreen> {
  LoadState<List<SchoolSubscriptionRow>> _state = const LoadState(
    loading: true,
  );

  PlatformAdminRepository get _repo =>
      widget.repository ?? ref.read(platformAdminRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await _repo.subscriptions();
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _edit(SchoolSubscriptionRow row) async {
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => InlineFormSheet(
        title: 'Langganan ${row.schoolName}',
        note: 'Tanggal pakai format YYYY-MM-DD.',
        fields: [
          FormFieldSpec.text(
            key: 'plan',
            label: 'Nama paket',
            initial: row.planName.isEmpty ? 'Standard' : row.planName,
          ),
          FormFieldSpec.text(
            key: 'students',
            label: 'Batas siswa',
            keyboard: TextInputType.number,
            initial: '${row.studentLimit}',
          ),
          FormFieldSpec.text(
            key: 'teachers',
            label: 'Batas guru',
            keyboard: TextInputType.number,
            initial: '${row.teacherLimit}',
          ),
          FormFieldSpec.text(
            key: 'expires',
            label: 'Berlaku s/d (YYYY-MM-DD)',
            initial:
                (row.expiresAt ?? DateTime.now().add(const Duration(days: 365)))
                    .toIso8601String()
                    .substring(0, 10),
          ),
        ],
        submitLabel: 'Simpan langganan',
        onSubmit: (values) async {
          final students = int.tryParse(values['students'] ?? '') ?? 0;
          final teachers = int.tryParse(values['teachers'] ?? '') ?? 0;
          final date =
              DateTime.tryParse(values['expires'] ?? '') ??
              DateTime.now().add(const Duration(days: 365));
          await _repo.setSubscription(
            row.schoolId,
            planName: values['plan'] ?? 'Standard',
            studentLimit: students,
            teacherLimit: teachers,
            expiresAt: date,
          );
        },
      ),
    );
    if (saved == true) {
      await _load();
    }
  }

  Future<void> _setStatus(SchoolSubscriptionRow row) async {
    final next = switch (row.status) {
      'active' => 'suspended',
      'suspended' => 'archived',
      _ => 'active',
    };
    if (!await confirmDialog(
      context,
      'Ubah status ${row.schoolName} menjadi $next?',
    )) {
      return;
    }
    try {
      await _repo.setSchoolStatus(row.schoolId, next);
      if (mounted) notify(context, 'Status diperbarui.');
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Langganan Sekolah')),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<List<SchoolSubscriptionRow>>(
        state: _state,
        retry: _load,
        emptyLabel: 'Belum ada sekolah.',
        builder: (rows) => ListView.builder(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(12),
          itemCount: rows.length,
          itemBuilder: (context, index) {
            final row = rows[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(row.schoolName),
                subtitle: Text(
                  '${row.configured ? row.planName : 'Belum diatur'} · '
                  '${row.status}\n'
                  'Siswa ${row.students}/${row.studentLimit} · '
                  'Guru ${row.teachers}/${row.teacherLimit}',
                ),
                isThreeLine: true,
                trailing: PopupMenuButton<String>(
                  onSelected: (value) {
                    if (value == 'edit') _edit(row);
                    if (value == 'status') _setStatus(row);
                  },
                  itemBuilder: (context) => const [
                    PopupMenuItem(value: 'edit', child: Text('Ubah langganan')),
                    PopupMenuItem(value: 'status', child: Text('Ubah status')),
                  ],
                ),
              ),
            );
          },
        ),
      ),
    ),
  );
}

class _ReasonDialog extends StatefulWidget {
  const _ReasonDialog({required this.title});
  final String title;

  @override
  State<_ReasonDialog> createState() => _ReasonDialogState();
}

class _ReasonDialogState extends State<_ReasonDialog> {
  final _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: Text(widget.title),
    content: TextField(
      controller: _controller,
      maxLines: 3,
      decoration: const InputDecoration(labelText: 'Alasan'),
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Batal'),
      ),
      FilledButton(
        onPressed: () {
          final text = _controller.text.trim();
          if (text.isEmpty) return;
          Navigator.pop(context, text);
        },
        child: const Text('Kirim'),
      ),
    ],
  );
}
