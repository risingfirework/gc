import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../auth/login_screen.dart';
import '../teacher/teacher_screens.dart';
import 'student_dashboard.dart';

class SchoolAccess {
  const SchoolAccess({
    required this.id,
    required this.name,
    required this.roles,
  });

  final String id;
  final String name;
  final List<String> roles;

  factory SchoolAccess.fromJson(Map<String, dynamic> json) {
    final roles = json['membership_roles'];
    if (roles is! List) {
      throw const FormatException(
        'Server belum menyediakan informasi peran sekolah. Perbarui server.',
      );
    }
    return SchoolAccess(
      id: json['id'] as String,
      name: json['name'] as String,
      roles: roles.cast<String>(),
    );
  }
}

class _AccountAccess {
  const _AccountAccess({required this.role, required this.schools});
  final String role;
  final List<SchoolAccess> schools;

  bool get canLearn =>
      role == 'student' || schools.any((s) => s.roles.contains('student'));
  bool get canManageSchool => schools.any(
    (s) => s.roles.any(
      (role) => ['operator', 'principal', 'teacher'].contains(role),
    ),
  );
}

class RoleDashboard extends ConsumerStatefulWidget {
  const RoleDashboard({super.key});

  @override
  ConsumerState<RoleDashboard> createState() => _RoleDashboardState();
}

class _RoleDashboardState extends ConsumerState<RoleDashboard> {
  late Future<_AccountAccess> access;
  bool loggingOut = false;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    access = _load();
  }

  Future<_AccountAccess> _load() async {
    final api = ref.read(apiClientProvider);
    final user = (await api.get('/auth/me'))['user'] as Map<String, dynamic>;
    final schools = (await api.get('/schools'))['schools'] as List<dynamic>;
    return _AccountAccess(
      role: user['role'] as String,
      schools: schools
          .map((item) => SchoolAccess.fromJson(item as Map<String, dynamic>))
          .toList(growable: false),
    );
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
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Keluar gagal: ${error.message}')),
        );
      }
    } finally {
      if (mounted) setState(() => loggingOut = false);
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<_AccountAccess>(
    future: access,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const Scaffold(body: Center(child: CircularProgressIndicator()));
      }
      if (snapshot.hasError) {
        return Scaffold(
          appBar: AppBar(title: const Text('SIAP SIAP LMS')),
          body: Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'Data akun gagal dimuat: ${snapshot.error}',
                  textAlign: TextAlign.center,
                ),
                TextButton(
                  onPressed: () => setState(_reload),
                  child: const Text('Coba lagi'),
                ),
                TextButton(
                  onPressed: loggingOut ? null : _logout,
                  child: Text(loggingOut ? 'Memproses...' : 'Keluar'),
                ),
              ],
            ),
          ),
        );
      }
      final account = snapshot.requireData;
      if (account.role == 'student' && !account.canManageSchool) {
        return const StudentDashboard();
      }
      return _StaffDashboard(account: account);
    },
  );
}

class _StaffDashboard extends StatefulWidget {
  const _StaffDashboard({required this.account});
  final _AccountAccess account;

  @override
  State<_StaffDashboard> createState() => _StaffDashboardState();
}

class _StaffDashboardState extends State<_StaffDashboard> {
  late List<SchoolAccess> schools;
  SchoolAccess? selected;

  @override
  void initState() {
    super.initState();
    schools = widget.account.schools
        .where(
          (school) => school.roles.any(
            (role) => ['operator', 'principal', 'teacher'].contains(role),
          ),
        )
        .toList();
    selected = schools.isEmpty ? null : schools.first;
  }

  @override
  Widget build(BuildContext context) {
    final school = selected;
    final isManager =
        school != null &&
        (school.roles.contains('operator') ||
            school.roles.contains('principal'));
    return Scaffold(
      appBar: AppBar(title: const Text('SIAP SIAP LMS')),
      body: ListView(
        padding: const EdgeInsets.all(20),
        children: [
          Text(
            'Beranda akun',
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 12),
          if (widget.account.role == 'teacher') ...[
            _DashboardTile(
              title: 'Ringkasan guru',
              subtitle: 'Paket, ujian, soal, dan penjualan',
              icon: Icons.insights_outlined,
              screen: const _TeacherOverviewScreen(),
            ),
            _DashboardTile(
              title: 'Kelola paket',
              subtitle: 'Buat, ubah, aktifkan, dan hapus paket',
              icon: Icons.inventory_2_outlined,
              screen: const TeacherPackagesScreen(),
            ),
            _DashboardTile(
              title: 'Kelola ujian',
              subtitle: 'Atur ujian, durasi, dan ambang lulus',
              icon: Icons.event_note_outlined,
              screen: const TeacherExamsScreen(),
            ),
            _DashboardTile(
              title: 'Bank soal',
              subtitle: 'Tambah dan sunting soal pilihan ganda',
              icon: Icons.help_outline,
              screen: const TeacherQuestionsScreen(),
            ),
            _DashboardTile(
              title: 'Pemantauan CBT',
              subtitle: 'Peserta, pembahasan, dan reset perangkat',
              icon: Icons.visibility_outlined,
              screen: const TeacherCBTMonitorScreen(),
            ),
          ],
          if (school != null) ...[
            DropdownButtonFormField<String>(
              initialValue: school.id,
              decoration: const InputDecoration(labelText: 'Sekolah'),
              items: [
                for (final item in schools)
                  DropdownMenuItem(
                    value: item.id,
                    child: Text(item.name, overflow: TextOverflow.ellipsis),
                  ),
              ],
              onChanged: (id) => setState(
                () => selected = schools.firstWhere((item) => item.id == id),
              ),
            ),
            const SizedBox(height: 8),
            Text('Peran sekolah: ${school.roles.map(_roleLabel).join(', ')}'),
            const SizedBox(height: 12),
            for (final section in _SchoolSection.values)
              if (section != _SchoolSection.members || isManager)
                _DashboardTile(
                  title: section.title,
                  subtitle: 'Lihat data ${school.name}',
                  icon: section.icon,
                  screen: _SchoolListScreen(school: school, section: section),
                ),
            const Text(
              'Untuk menambah atau mengubah data sekolah, gunakan web.',
            ),
          ] else if (widget.account.role != 'teacher') ...[
            const Text(
              'Menu untuk peran akun ini belum tersedia di Android. Gunakan web.',
            ),
          ] else ...[
            const Text(
              'Belum ada keanggotaan sekolah aktif sebagai guru atau pengelola.',
            ),
          ],
          if (widget.account.canLearn)
            const _DashboardTile(
              title: 'Menu siswa',
              subtitle: 'Belajar dan ujian',
              icon: Icons.menu_book_outlined,
              screen: StudentDashboard(),
            ),
          const _DashboardTile(
            title: 'Profil',
            subtitle: 'Kelola akun dan keluar',
            icon: Icons.person_outline,
            screen: StudentProfileScreen(),
          ),
        ],
      ),
    );
  }
}

String _roleLabel(String role) => switch (role) {
  'operator' => 'Operator',
  'principal' => 'Kepala sekolah',
  'teacher' => 'Guru',
  'student' => 'Siswa',
  _ => role,
};

class _DashboardTile extends StatelessWidget {
  const _DashboardTile({
    required this.title,
    required this.subtitle,
    required this.icon,
    required this.screen,
  });
  final String title;
  final String subtitle;
  final IconData icon;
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

enum _SchoolSection {
  years(
    'Tahun ajaran',
    'academic-years',
    'academic_years',
    Icons.calendar_month,
  ),
  classes('Kelas / rombel', 'classes', 'classes', Icons.groups_outlined),
  subjects('Mata pelajaran', 'subjects', 'subjects', Icons.subject),
  members('Anggota sekolah', 'members', 'members', Icons.people_outline);

  const _SchoolSection(this.title, this.path, this.key, this.icon);
  final String title;
  final String path;
  final String key;
  final IconData icon;
}

class _SchoolListScreen extends ConsumerStatefulWidget {
  const _SchoolListScreen({required this.school, required this.section});
  final SchoolAccess school;
  final _SchoolSection section;

  @override
  ConsumerState<_SchoolListScreen> createState() => _SchoolListScreenState();
}

class _SchoolListScreenState extends ConsumerState<_SchoolListScreen> {
  late Future<List<Map<String, dynamic>>> items;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    items = _load();
  }

  Future<List<Map<String, dynamic>>> _load() async {
    final result = await ref
        .read(apiClientProvider)
        .get('/schools/${widget.school.id}/${widget.section.path}');
    return (result[widget.section.key] as List<dynamic>)
        .cast<Map<String, dynamic>>();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(widget.section.title)),
    body: FutureBuilder<List<Map<String, dynamic>>>(
      future: items,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _Retry(
            message: 'Data gagal dimuat: ${snapshot.error}',
            retry: () => setState(_reload),
          );
        }
        final data = snapshot.requireData;
        if (data.isEmpty) return const Center(child: Text('Belum ada data.'));
        return ListView.builder(
          itemCount: data.length,
          itemBuilder: (context, index) {
            final item = data[index];
            final subtitle = switch (widget.section) {
              _SchoolSection.years =>
                '${item['starts_on']} – ${item['ends_on']}${item['is_current'] == true ? ' · Aktif' : ''}',
              _SchoolSection.classes => 'Tingkat ${item['grade_level']}',
              _SchoolSection.subjects =>
                '${item['code']} · ${item['is_active'] == true ? 'Aktif' : 'Tidak aktif'}',
              _SchoolSection.members =>
                '${_roleLabel(item['role'] as String)} · ${item['email']}',
            };
            return ListTile(
              title: Text(item['name'] as String),
              subtitle: Text(subtitle),
            );
          },
        );
      },
    ),
  );
}

class _TeacherOverviewScreen extends ConsumerStatefulWidget {
  const _TeacherOverviewScreen();

  @override
  ConsumerState<_TeacherOverviewScreen> createState() =>
      _TeacherOverviewScreenState();
}

class _TeacherOverviewScreenState
    extends ConsumerState<_TeacherOverviewScreen> {
  late Future<Map<String, dynamic>> overview;
  @override
  void initState() {
    super.initState();
    _reload();
  }

  void _reload() {
    overview = _load();
  }

  Future<Map<String, dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/teacher/dashboard'))['overview']
          as Map<String, dynamic>;

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Ringkasan guru')),
    body: FutureBuilder<Map<String, dynamic>>(
      future: overview,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return _Retry(
            message: 'Ringkasan gagal dimuat: ${snapshot.error}',
            retry: () => setState(_reload),
          );
        }
        final data = snapshot.requireData;
        return ListView(
          children: [
            ListTile(
              title: const Text('Paket'),
              trailing: Text('${data['total_packages']}'),
            ),
            ListTile(
              title: const Text('Ujian'),
              trailing: Text('${data['total_exams']}'),
            ),
            ListTile(
              title: const Text('Soal'),
              trailing: Text('${data['total_questions']}'),
            ),
            ListTile(
              title: const Text('Penjualan'),
              trailing: Text('${data['total_sales']}'),
            ),
          ],
        );
      },
    ),
  );
}

class _Retry extends StatelessWidget {
  const _Retry({required this.message, required this.retry});
  final String message;
  final VoidCallback retry;

  @override
  Widget build(BuildContext context) => Center(
    child: Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(message, textAlign: TextAlign.center),
        TextButton(onPressed: retry, child: const Text('Coba lagi')),
      ],
    ),
  );
}
