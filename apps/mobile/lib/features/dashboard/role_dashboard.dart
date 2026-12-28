import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../auth/login_screen.dart';
import '../notifications/notifications_button.dart';
import '../eraport/eraport_screens.dart';
import '../eraport/school_report_screen.dart';
import '../platform/platform_repository.dart';
import '../platform/platform_screens.dart';
import '../school/school_admin_screens.dart';
import '../school/school_attendance_screens.dart';
import '../school/school_billing_screen.dart';
import '../school/school_import_screen.dart';
import '../school/schedule_admin_screen.dart';
import '../teacher/cbt_access_screen.dart';
import '../teacher/journal_screens.dart';
import '../teacher/teacher_screens.dart';
import '../teacher/teacher_verification_screen.dart';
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
  int _tab = 0;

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
    final isTeacher = widget.account.role == 'teacher';
    // Tab konsisten lintas peran: Sekolah, Guru (bila guru), Akun.
    final tabs = <_NavTab>[
      if (school != null)
        _NavTab(
          label: 'Sekolah',
          icon: Icons.account_balance_outlined,
          body: _SchoolTab(
            schools: schools,
            selected: school,
            isManager: isManager,
            onSelect: (id) => setState(
              () => selected = schools.firstWhere((item) => item.id == id),
            ),
          ),
        ),
      if (isTeacher)
        _NavTab(
          label: 'Guru',
          icon: Icons.cast_for_education_outlined,
          body: const _TeacherTab(),
        ),
      if (platformAdminRoles.contains(widget.account.role))
        _NavTab(
          label: 'Admin',
          icon: Icons.shield_outlined,
          body: PlatformAdminScreen(role: widget.account.role),
        ),
      _NavTab(
        label: 'Akun',
        icon: Icons.person_outline,
        body: _AccountTab(
          canLearn: widget.account.canLearn,
          hint: school == null
              ? (isTeacher
                    ? 'Belum ada keanggotaan sekolah aktif sebagai guru atau '
                          'pengelola.'
                    : platformAdminRoles.contains(widget.account.role)
                    ? 'Kelola platform lewat tab Admin; sebagian menu lain '
                          'tersedia di web.'
                    : 'Menu untuk peran akun ini belum tersedia di Android. '
                          'Gunakan web.')
              : null,
        ),
      ),
    ];
    final index = _tab.clamp(0, tabs.length - 1);
    return Scaffold(
      appBar: AppBar(
        title: const Text('SIAP SIAP LMS'),
        actions: const [NotificationsButton()],
      ),
      body: IndexedStack(
        index: index,
        children: [for (final t in tabs) t.body],
      ),
      // NavigationBar Flutter mewajibkan minimal 2 destination; bila hanya
      // satu tab (mis. owner tanpa sekolah & bukan guru), sembunyikan navigasi.
      bottomNavigationBar: tabs.length >= 2
          ? NavigationBar(
              selectedIndex: index,
              onDestinationSelected: (value) => setState(() => _tab = value),
              destinations: [
                for (final t in tabs)
                  NavigationDestination(icon: Icon(t.icon), label: t.label),
              ],
            )
          : null,
    );
  }
}

class _NavTab {
  const _NavTab({required this.label, required this.icon, required this.body});
  final String label;
  final IconData icon;
  final Widget body;
}

class _TeacherTab extends StatelessWidget {
  const _TeacherTab();

  @override
  Widget build(BuildContext context) => ListView(
    padding: const EdgeInsets.all(20),
    children: const [
      Text('Menu guru', style: TextStyle(fontSize: 18)),
      SizedBox(height: 12),
      _DashboardTile(
        title: 'Ringkasan guru',
        subtitle: 'Paket, ujian, soal, dan penjualan',
        icon: Icons.insights_outlined,
        screen: _TeacherOverviewScreen(),
      ),
      _DashboardTile(
        title: 'Kelola paket',
        subtitle: 'Buat, ubah, aktifkan, dan hapus paket',
        icon: Icons.inventory_2_outlined,
        screen: TeacherPackagesScreen(),
      ),
      _DashboardTile(
        title: 'Kelola ujian',
        subtitle: 'Atur ujian, durasi, dan ambang lulus',
        icon: Icons.event_note_outlined,
        screen: TeacherExamsScreen(),
      ),
      _DashboardTile(
        title: 'Bank soal',
        subtitle: 'Tambah dan sunting soal pilihan ganda',
        icon: Icons.help_outline,
        screen: TeacherQuestionsScreen(),
      ),
      _DashboardTile(
        title: 'Pemantauan CBT',
        subtitle: 'Peserta, pembahasan, dan reset perangkat',
        icon: Icons.visibility_outlined,
        screen: TeacherCBTMonitorScreen(),
      ),
      _DashboardTile(
        title: 'Jurnal Mengajar',
        subtitle: 'Catat materi, kegiatan, dan jam mengajar per kelas',
        icon: Icons.menu_book_outlined,
        screen: TeachingJournalScreen(),
      ),
      _DashboardTile(
        title: 'Jadwal Mengajar',
        subtitle: 'Lihat slot KBM milik Anda per hari',
        icon: Icons.schedule_outlined,
        screen: TeacherScheduleScreen(),
      ),
      _DashboardTile(
        title: 'Akses CBT saya',
        subtitle: 'Paket, pembayaran, dan riwayat verifikasi',
        icon: Icons.workspace_premium_outlined,
        screen: TeacherCBTAccessScreen(),
      ),
      _DashboardTile(
        title: 'Verifikasi guru',
        subtitle: 'Status akun dan ajukan sanggahan',
        icon: Icons.badge_outlined,
        screen: TeacherVerificationScreen(),
      ),
    ],
  );
}

class _SchoolTab extends StatelessWidget {
  const _SchoolTab({
    required this.schools,
    required this.selected,
    required this.isManager,
    required this.onSelect,
  });

  final List<SchoolAccess> schools;
  final SchoolAccess selected;
  final bool isManager;
  final void Function(String id) onSelect;

  @override
  Widget build(BuildContext context) {
    final school = selected;
    return ListView(
      padding: const EdgeInsets.all(20),
      children: [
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
          onChanged: (id) {
            if (id != null) onSelect(id);
          },
        ),
        const SizedBox(height: 8),
        Text('Peran sekolah: ${school.roles.map(_roleLabel).join(', ')}'),
        const SizedBox(height: 12),
        _DashboardTile(
          title: 'Tahun ajaran',
          subtitle: isManager
              ? 'Buat dan tetapkan tahun ajaran aktif'
              : 'Lihat tahun ajaran ${school.name}',
          icon: Icons.calendar_month,
          screen: AcademicYearsScreen(
            schoolId: school.id,
            canManage: isManager,
          ),
        ),
        _DashboardTile(
          title: 'Kelas / rombel',
          subtitle: isManager
              ? 'Buat kelas dan kelola penugasan'
              : 'Lihat daftar kelas',
          icon: Icons.groups_outlined,
          screen: SchoolClassesScreen(
            schoolId: school.id,
            canManage: isManager,
          ),
        ),
        _DashboardTile(
          title: 'Mata pelajaran',
          subtitle: isManager
              ? 'Lihat dan tambah mata pelajaran'
              : 'Lihat mata pelajaran',
          icon: Icons.subject,
          screen: SchoolSubjectsScreen(
            schoolId: school.id,
            canManage: isManager,
          ),
        ),
        if (isManager)
          _DashboardTile(
            title: 'Anggota sekolah',
            subtitle: 'Cari, saring, tangguhkan, atau aktifkan',
            icon: Icons.people_outline,
            screen: SchoolMembersScreen(
              schoolId: school.id,
              canManage: school.roles.contains('operator'),
            ),
          ),
        if (isManager)
          _DashboardTile(
            title: 'Panduan mulai',
            subtitle: 'Daftar periksa kesiapan sekolah',
            icon: Icons.task_alt,
            screen: SchoolOnboardingScreen(schoolId: school.id),
          ),
        if (isManager)
          _DashboardTile(
            title: 'Identitas & domain',
            subtitle: 'Nama, slug, warna, domain, bank soal',
            icon: Icons.palette_outlined,
            screen: SchoolBrandingScreen(
              schoolId: school.id,
              schoolName: school.name,
              canManage: school.roles.contains('operator'),
            ),
          ),
        if (isManager)
          _DashboardTile(
            title: 'Audit log',
            subtitle: 'Riwayat perubahan sekolah',
            icon: Icons.fact_check_outlined,
            screen: SchoolAuditScreen(schoolId: school.id),
          ),
        if (isManager)
          _DashboardTile(
            title: 'Absensi Siswa',
            subtitle: 'Catat kehadiran harian dan rekap per kelas',
            icon: Icons.how_to_reg_outlined,
            screen: StudentAttendanceScreen(schoolId: school.id),
          ),
        if (isManager)
          _DashboardTile(
            title: 'Absensi Guru',
            subtitle: 'Catat kehadiran guru dan rekap rentang tanggal',
            icon: Icons.badge_outlined,
            screen: TeacherAttendanceScreen(schoolId: school.id),
          ),
        if (school.roles.contains('operator'))
          _DashboardTile(
            title: 'Jadwal KBM',
            subtitle: 'Atur slot pelajaran per kelas',
            icon: Icons.calendar_today_outlined,
            screen: ScheduleAdminScreen(schoolId: school.id),
          ),
        if (school.roles.contains('operator'))
          _DashboardTile(
            title: 'Langganan',
            subtitle: 'Status paket, beli/perpanjang, riwayat order',
            icon: Icons.credit_card_outlined,
            screen: SchoolBillingScreen(schoolId: school.id),
          ),
        _DashboardTile(
          title: 'e-Rapor',
          subtitle: 'Periode, nilai, persetujuan, terbitkan rapor',
          icon: Icons.school_outlined,
          screen: ReportPeriodsScreen(schoolId: school.id),
        ),
        _DashboardTile(
          title: 'Laporan sekolah',
          subtitle: 'Rekap nilai rapor dan hasil CBT',
          icon: Icons.summarize_outlined,
          screen: SchoolReportScreen(schoolId: school.id),
        ),
        if (school.roles.contains('operator'))
          _DashboardTile(
            title: 'Impor siswa & guru',
            subtitle: 'Validasi CSV sebelum impor massal',
            icon: Icons.upload_file_outlined,
            screen: SchoolImportScreen(schoolId: school.id),
          ),
        const Text('Ekspor laporan Excel tersedia di web.'),
      ],
    );
  }
}

class _AccountTab extends StatelessWidget {
  const _AccountTab({required this.canLearn, this.hint});
  final bool canLearn;
  final String? hint;

  @override
  Widget build(BuildContext context) => ListView(
    padding: const EdgeInsets.all(20),
    children: [
      const Text('Akun', style: TextStyle(fontSize: 18)),
      if (hint != null)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: Text(hint!),
        ),
      const SizedBox(height: 12),
      if (canLearn)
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
  );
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
