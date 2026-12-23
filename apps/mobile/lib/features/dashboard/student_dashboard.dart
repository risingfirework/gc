import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../analytics/analytics_screen.dart';
import '../auth/login_screen.dart';
import '../catalog/catalog_screen.dart';
import '../exam_cbt/exam_screen.dart';
import '../notifications/notifications_button.dart';
import 'student_more_screens.dart';
import 'student_repository.dart';

class StudentDashboard extends StatelessWidget {
  const StudentDashboard({super.key});

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('SIAP SIAP LMS'),
      actions: const [NotificationsButton()],
    ),
    body: ListView(
      padding: const EdgeInsets.all(20),
      children: [
        Text('Beranda siswa', style: Theme.of(context).textTheme.headlineSmall),
        const SizedBox(height: 8),
        const Text('Pilih menu untuk mulai belajar.'),
        const SizedBox(height: 20),
        _MenuTile(
          icon: Icons.menu_book_outlined,
          title: 'Belajar Saya',
          subtitle: 'Paket dan hasil ujian yang dimiliki',
          screen: const OwnedPackagesScreen(),
        ),
        _MenuTile(
          icon: Icons.grid_view_outlined,
          title: 'Katalog',
          subtitle: 'Lihat paket belajar',
          screen: const CatalogScreen(),
        ),
        _MenuTile(
          icon: Icons.edit_note_outlined,
          title: 'Ujian CBT',
          subtitle: 'Cari ujian dengan token',
          screen: const CBTLookupScreen(),
        ),
        _MenuTile(
          icon: Icons.leaderboard_outlined,
          title: 'Ranking Global',
          subtitle: 'Lihat peringkat siswa',
          screen: const StudentRankingScreen(),
        ),
        _MenuTile(
          icon: Icons.receipt_long_outlined,
          title: 'Pesanan',
          subtitle: 'Riwayat dan status pembayaran',
          screen: const StudentOrdersScreen(),
        ),
        _MenuTile(
          icon: Icons.ondemand_video_outlined,
          title: 'Video',
          subtitle: 'Video dari platform',
          screen: const StudentVideosScreen(),
        ),
        _MenuTile(
          icon: Icons.rate_review_outlined,
          title: 'Testimoni',
          subtitle: 'Ceritakan pengalaman belajar',
          screen: const StudentTestimonialScreen(),
        ),
        _MenuTile(
          icon: Icons.person_outline,
          title: 'Profil',
          subtitle: 'Kelola akun dan keluar',
          screen: const StudentProfileScreen(),
        ),
      ],
    ),
  );
}

class _MenuTile extends StatelessWidget {
  const _MenuTile({
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.screen,
  });
  final IconData icon;
  final String title;
  final String subtitle;
  final Widget screen;

  @override
  Widget build(BuildContext context) => Card(
    margin: const EdgeInsets.only(bottom: 12),
    child: ListTile(
      leading: Icon(icon),
      title: Text(title),
      subtitle: Text(subtitle),
      trailing: const Icon(Icons.chevron_right),
      onTap: () => Navigator.push(
        context,
        MaterialPageRoute<void>(builder: (_) => screen),
      ),
    ),
  );
}

class OwnedPackagesScreen extends ConsumerStatefulWidget {
  const OwnedPackagesScreen({super.key});

  @override
  ConsumerState<OwnedPackagesScreen> createState() =>
      _OwnedPackagesScreenState();
}

class _OwnedPackagesScreenState extends ConsumerState<OwnedPackagesScreen> {
  late Future<List<StudentPackage>> packages;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    packages = StudentRepository(ref.read(apiClientProvider)).ownedPackages();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Belajar Saya'),
      actions: [
        IconButton(
          tooltip: 'Muat ulang',
          onPressed: () => setState(_reload),
          icon: const Icon(Icons.refresh),
        ),
      ],
    ),
    body: FutureBuilder<List<StudentPackage>>(
      future: packages,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _ErrorText('Paket gagal dimuat: ${snapshot.error}');
        }
        final items = snapshot.requireData;
        if (items.isEmpty) {
          return const Center(child: Text('Belum ada paket yang dimiliki.'));
        }
        return ListView(
          padding: const EdgeInsets.all(16),
          children: [
            for (final item in items) _OwnedPackageTile(package: item),
          ],
        );
      },
    ),
  );
}

class _OwnedPackageTile extends ConsumerStatefulWidget {
  const _OwnedPackageTile({required this.package});
  final StudentPackage package;

  @override
  ConsumerState<_OwnedPackageTile> createState() => _OwnedPackageTileState();
}

class _OwnedPackageTileState extends ConsumerState<_OwnedPackageTile> {
  Future<List<StudentExam>>? exams;

  void _reload() {
    exams = StudentRepository(
      ref.read(apiClientProvider),
    ).packageExams(widget.package.id);
  }

  @override
  Widget build(BuildContext context) => Card(
    child: ExpansionTile(
      title: Text(widget.package.title),
      onExpansionChanged: (expanded) {
        if (expanded) setState(_reload);
      },
      children: [
        if (exams != null)
          FutureBuilder<List<StudentExam>>(
            future: exams,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Padding(
                  padding: EdgeInsets.all(16),
                  child: CircularProgressIndicator(),
                );
              }
              if (snapshot.hasError) {
                return _ErrorText('Ujian gagal dimuat: ${snapshot.error}');
              }
              final items = snapshot.requireData;
              if (items.isEmpty) {
                return const ListTile(title: Text('Belum ada ujian.'));
              }
              return Column(
                children: [
                  for (final exam in items)
                    _ExamTile(
                      exam: exam,
                      onReturn: () {
                        if (mounted) setState(_reload);
                      },
                    ),
                ],
              );
            },
          ),
      ],
    ),
  );
}

class CBTLookupScreen extends ConsumerStatefulWidget {
  const CBTLookupScreen({super.key});

  @override
  ConsumerState<CBTLookupScreen> createState() => _CBTLookupScreenState();
}

class _CBTLookupScreenState extends ConsumerState<CBTLookupScreen> {
  final token = TextEditingController();
  Future<List<CBTLookupPackage>>? results;
  String searchedToken = '';

  @override
  void dispose() {
    token.dispose();
    super.dispose();
  }

  void _search() {
    final value = token.text.trim().toUpperCase();
    if (value.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Masukkan token CBT terlebih dahulu.')),
      );
      return;
    }
    setState(() {
      searchedToken = value;
      results = StudentRepository(ref.read(apiClientProvider)).lookupCBT(value);
    });
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Ujian CBT')),
    body: ListView(
      padding: const EdgeInsets.all(20),
      children: [
        TextField(
          controller: token,
          textCapitalization: TextCapitalization.characters,
          decoration: const InputDecoration(labelText: 'Token CBT'),
          onSubmitted: (_) => _search(),
        ),
        const SizedBox(height: 12),
        FilledButton(onPressed: _search, child: const Text('Cari ujian')),
        if (results != null)
          FutureBuilder<List<CBTLookupPackage>>(
            future: results,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Center(child: CircularProgressIndicator());
              }
              if (snapshot.hasError) {
                return _ErrorText('Pencarian gagal: ${snapshot.error}');
              }
              final items = snapshot.requireData;
              if (items.isEmpty) {
                return const Padding(
                  padding: EdgeInsets.only(top: 20),
                  child: Text('Tidak ada ujian aktif untuk token ini.'),
                );
              }
              return Column(
                children: [
                  for (final item in items)
                    Card(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          ListTile(title: Text(item.title)),
                          if (item.exams.isEmpty)
                            const ListTile(
                              title: Text('Belum ada ujian aktif.'),
                            ),
                          for (final exam in item.exams)
                            _ExamTile(
                              exam: exam,
                              token: searchedToken,
                              onReturn: () {
                                if (mounted) _search();
                              },
                            ),
                        ],
                      ),
                    ),
                ],
              );
            },
          ),
      ],
    ),
  );
}

class _ExamTile extends StatelessWidget {
  const _ExamTile({
    required this.exam,
    required this.onReturn,
    this.token = '',
  });
  final StudentExam exam;
  final String token;
  final VoidCallback onReturn;

  @override
  Widget build(BuildContext context) {
    final String action;
    if (exam.submitted) {
      action = exam.scoreReleased ? 'Lihat hasil' : 'Nilai belum dirilis';
    } else if (exam.examType == 'cbt' && token.isEmpty) {
      action = 'Gunakan menu Ujian CBT';
    } else {
      action = 'Mulai';
    }
    final enabled = exam.submitted
        ? exam.scoreReleased && exam.userExamId != null
        : exam.examType != 'cbt' || token.isNotEmpty;
    return ListTile(
      title: Text(exam.title),
      subtitle: Text(
        '${exam.totalQuestions} soal · ${exam.durationMinutes} menit'
        '${exam.score != null && exam.scoreReleased ? ' · Nilai ${exam.score!.toStringAsFixed(1)}' : ''}',
      ),
      trailing: TextButton(
        onPressed: !enabled
            ? null
            : () async {
                await Navigator.push(
                  context,
                  MaterialPageRoute<void>(
                    builder: (_) => exam.submitted
                        ? AnalyticsScreen(userExamId: exam.userExamId!)
                        : ExamScreen(examId: exam.id, initialToken: token),
                  ),
                );
                onReturn();
              },
        child: Text(action),
      ),
    );
  }
}

class StudentProfileScreen extends ConsumerStatefulWidget {
  const StudentProfileScreen({super.key});

  @override
  ConsumerState<StudentProfileScreen> createState() =>
      _StudentProfileScreenState();
}

class _StudentProfileScreenState extends ConsumerState<StudentProfileScreen> {
  late Future<Map<String, dynamic>> user;
  bool loggingOut = false;

  @override
  void initState() {
    super.initState();
    user = StudentRepository(ref.read(apiClientProvider)).currentUser();
  }

  Future<void> _logout() async {
    setState(() => loggingOut = true);
    try {
      await ref.read(apiClientProvider).logout();
      if (!mounted) return;
      Navigator.of(context).pushAndRemoveUntil(
        MaterialPageRoute<void>(builder: (_) => const LoginScreen()),
        (_) => false,
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Keluar gagal: ${error.message}')));
    } finally {
      if (mounted) setState(() => loggingOut = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Profil')),
    body: FutureBuilder<Map<String, dynamic>>(
      future: user,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _ErrorText('Profil gagal dimuat: ${snapshot.error}');
        }
        final data = snapshot.requireData;
        return ListView(
          padding: const EdgeInsets.all(20),
          children: [
            ListTile(
              title: const Text('Nama'),
              subtitle: Text(data['name'] as String),
            ),
            ListTile(
              title: const Text('Email'),
              subtitle: Text(data['email'] as String),
            ),
            ListTile(
              title: const Text('Jenjang'),
              subtitle: Text(data['school_level'] as String),
            ),
            const SizedBox(height: 16),
            FilledButton(
              onPressed: () async {
                final updated = await Navigator.push<bool>(
                  context,
                  MaterialPageRoute<bool>(
                    builder: (_) => StudentProfileEditScreen(user: data),
                  ),
                );
                if (updated == true && mounted) {
                  setState(() {
                    user = StudentRepository(
                      ref.read(apiClientProvider),
                    ).currentUser();
                  });
                }
              },
              child: const Text('Ubah profil'),
            ),
            const SizedBox(height: 8),
            OutlinedButton(
              onPressed: loggingOut ? null : _logout,
              child: Text(loggingOut ? 'Memproses...' : 'Keluar'),
            ),
          ],
        );
      },
    ),
  );
}

class _ErrorText extends StatelessWidget {
  const _ErrorText(this.message);
  final String message;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.all(16),
    child: Text(
      message,
      style: TextStyle(color: Theme.of(context).colorScheme.error),
    ),
  );
}
