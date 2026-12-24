import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import '../common/image_picker_helper.dart';

class TeacherVerificationInfo {
  const TeacherVerificationInfo({
    required this.status,
    required this.emailVerified,
    this.rejectionReason = '',
    this.appealImage = '',
  });

  final String status;
  final bool emailVerified;
  final String rejectionReason;
  final String appealImage;

  bool get approved => status == 'approved';
  bool get pending => status == 'pending';
  bool get rejected => status == 'rejected';

  String get statusLabel => switch (status) {
    'approved' => 'Terverifikasi',
    'pending' => 'Menunggu pemeriksaan',
    'rejected' => 'Ditolak',
    '' => 'Belum diajukan',
    _ => status,
  };

  factory TeacherVerificationInfo.fromJson(Map<String, dynamic> json) =>
      TeacherVerificationInfo(
        status: json['teacher_verification_status']?.toString() ?? '',
        emailVerified: json['email_verified'] == true,
        rejectionReason: json['teacher_rejection_reason']?.toString() ?? '',
        appealImage: json['teacher_appeal_image']?.toString() ?? '',
      );
}

class TeacherVerificationRepository {
  const TeacherVerificationRepository(this._api);
  final ApiClient _api;

  Future<TeacherVerificationInfo> me() async =>
      TeacherVerificationInfo.fromJson(
        (await _api.get('/auth/me'))['user'] as Map<String, dynamic>,
      );

  Future<void> appeal(String imageDataUri) =>
      _api.post('/teacher/appeal', {'appeal_image_data_url': imageDataUri});
}

final teacherVerificationRepositoryProvider =
    Provider<TeacherVerificationRepository>(
      (ref) => TeacherVerificationRepository(ref.watch(apiClientProvider)),
    );

class TeacherVerificationScreen extends ConsumerStatefulWidget {
  const TeacherVerificationScreen({super.key, this.repository});

  final TeacherVerificationRepository? repository;

  @override
  ConsumerState<TeacherVerificationScreen> createState() =>
      _TeacherVerificationScreenState();
}

class _TeacherVerificationScreenState
    extends ConsumerState<TeacherVerificationScreen> {
  LoadState<TeacherVerificationInfo> _state = const LoadState(loading: true);
  bool _submitting = false;
  File? _picked;

  TeacherVerificationRepository get _repo =>
      widget.repository ?? ref.read(teacherVerificationRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final info = await _repo.me();
      if (!mounted) return;
      setState(() => _state = LoadState.value(info));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _pickImage() async {
    final file = await pickImageFromGallery();
    if (file == null) return;
    setState(() => _picked = file);
  }

  Future<void> _submitAppeal() async {
    final file = _picked;
    if (file == null) {
      notify(context, 'Pilih foto bukti (KTP/SIMPKB) terlebih dahulu.');
      return;
    }
    setState(() => _submitting = true);
    try {
      final dataUri = await imageToDataUri(file);
      await _repo.appeal(dataUri);
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _picked = null;
      });
      notify(context, 'Sanggahan terkirim. Status menjadi menunggu.');
      await _load();
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _submitting = false);
      notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Verifikasi Guru')),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<TeacherVerificationInfo>(
        state: _state,
        retry: _load,
        builder: (info) => ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(16),
          children: [
            Card(
              child: ListTile(
                leading: Icon(
                  info.approved
                      ? Icons.verified_user
                      : info.rejected
                      ? Icons.report_gmailerrorred
                      : Icons.hourglass_empty,
                  color: info.approved
                      ? Colors.green
                      : info.rejected
                      ? Colors.redAccent
                      : Colors.orangeAccent,
                ),
                title: Text('Status: ${info.statusLabel}'),
                subtitle: Text(
                  info.approved
                      ? 'Akun guru Anda sudah diverifikasi operator.'
                      : info.pending
                      ? 'Operator sedang memeriksa berkas Anda.'
                      : info.rejected
                      ? 'Alasan: ${info.rejectionReason.isEmpty ? '-' : info.rejectionReason}'
                      : 'Ajukan verifikasi untuk dapat menerbitkan CBT berbayar.',
                ),
                isThreeLine: true,
              ),
            ),
            if (!info.emailVerified)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Text(
                  'Email belum diverifikasi. Cek kotak masuk untuk menautkannya.',
                  style: TextStyle(color: Colors.orange.shade800),
                ),
              ),
            if (info.rejected) ...[
              const SizedBox(height: 12),
              Text(
                'Ajukan sanggahan',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const Text(
                'Unggah ulang bukti yang jelas (KTP / screenshot SIMPKB).',
                style: TextStyle(fontSize: 12),
              ),
              const SizedBox(height: 8),
              OutlinedButton.icon(
                onPressed: _submitting ? null : _pickImage,
                icon: const Icon(Icons.image_outlined),
                label: Text(_picked == null ? 'Pilih gambar' : 'Ganti gambar'),
              ),
              if (_picked != null)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Image.file(_picked!, height: 200, fit: BoxFit.contain),
                ),
              const SizedBox(height: 8),
              FilledButton(
                onPressed: _submitting ? null : _submitAppeal,
                child: Text(_submitting ? 'Mengirim...' : 'Kirim sanggahan'),
              ),
            ],
          ],
        ),
      ),
    ),
  );
}
