import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import 'school_admin_repository.dart';

class SchoolAdminScreen extends ConsumerWidget {
  const SchoolAdminScreen({
    super.key,
    required this.schoolId,
    required this.schoolName,
    required this.canManage,
    required this.schoolLevel,
  });

  final String schoolId;
  final String schoolName;
  final bool canManage;
  final String schoolLevel;

  @override
  Widget build(BuildContext context, WidgetRef ref) => Scaffold(
    appBar: AppBar(title: Text(schoolName)),
    body: ListView(
      padding: const EdgeInsets.all(20),
      children: [
        Text(
          canManage
              ? 'Kelola data sekolah.'
              : 'Anda melihat data sebagai kepala sekolah (baca-saja).',
        ),
        const SizedBox(height: 12),
        _tile(
          context,
          icon: Icons.calendar_month,
          title: 'Tahun ajaran',
          subtitle: 'Buat dan tetapkan tahun ajaran aktif',
          screen: AcademicYearsScreen(schoolId: schoolId, canManage: canManage),
        ),
        _tile(
          context,
          icon: Icons.groups_outlined,
          title: 'Kelas / rombel',
          subtitle: 'Buat kelas dan kelola penugasan',
          screen: SchoolClassesScreen(schoolId: schoolId, canManage: canManage),
        ),
        _tile(
          context,
          icon: Icons.subject,
          title: 'Mata pelajaran',
          subtitle: 'Daftar dan tambah mata pelajaran',
          screen: SchoolSubjectsScreen(
            schoolId: schoolId,
            canManage: canManage,
          ),
        ),
        _tile(
          context,
          icon: Icons.people_outline,
          title: 'Anggota sekolah',
          subtitle: 'Cari, saring, tangguhkan, atau aktifkan',
          screen: SchoolMembersScreen(schoolId: schoolId, canManage: canManage),
        ),
        _tile(
          context,
          icon: Icons.task_alt,
          title: 'Panduan mulai',
          subtitle: 'Daftar periksa kesiapan sekolah',
          screen: SchoolOnboardingScreen(schoolId: schoolId),
        ),
        _tile(
          context,
          icon: Icons.palette_outlined,
          title: 'Identitas & domain',
          subtitle: 'Nama, slug, warna, domain, bank soal',
          screen: SchoolBrandingScreen(
            schoolId: schoolId,
            schoolName: schoolName,
            canManage: canManage,
          ),
        ),
        _tile(
          context,
          icon: Icons.fact_check_outlined,
          title: 'Audit log',
          subtitle: 'Riwayat perubahan sekolah',
          screen: SchoolAuditScreen(schoolId: schoolId),
        ),
      ],
    ),
  );

  Widget _tile(
    BuildContext context, {
    required IconData icon,
    required String title,
    required String subtitle,
    required Widget screen,
  }) => Card(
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

// ---------------------------------------------------------------------------
// Tahun ajaran
// ---------------------------------------------------------------------------

class AcademicYearsScreen extends ConsumerStatefulWidget {
  const AcademicYearsScreen({
    super.key,
    required this.schoolId,
    required this.canManage,
  });

  final String schoolId;
  final bool canManage;

  @override
  ConsumerState<AcademicYearsScreen> createState() =>
      _AcademicYearsScreenState();
}

class _AcademicYearsScreenState extends ConsumerState<AcademicYearsScreen> {
  LoadState<List<AcademicYear>> _state = const LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<List<AcademicYear>>.busy());
    try {
      final items = await ref
          .read(schoolAdminRepositoryProvider)
          .academicYears(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState<List<AcademicYear>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<List<AcademicYear>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _create() async {
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => _AcademicYearForm(
        initiallyCurrent: _state.data?.any((item) => item.isCurrent) != true,
        onSubmit: (input) => ref
            .read(schoolAdminRepositoryProvider)
            .createAcademicYear(
              widget.schoolId,
              name: input['name'] as String,
              startsOn: input['starts_on'] as String,
              endsOn: input['ends_on'] as String,
              isCurrent: input['is_current'] as bool,
            ),
      ),
    );
    if (saved == true) await _reload();
  }

  Future<void> _makeCurrent(AcademicYear year) async {
    if (!await confirmDialog(
      context,
      'Jadikan ${year.name} sebagai tahun ajaran aktif?',
    )) {
      return;
    }
    try {
      await ref
          .read(schoolAdminRepositoryProvider)
          .setCurrentAcademicYear(widget.schoolId, year.id);
      if (!mounted) return;
      notify(context, 'Tahun ajaran aktif diperbarui.');
      await _reload();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Tahun ajaran')),
    floatingActionButton: widget.canManage
        ? FloatingActionButton.extended(
            onPressed: _create,
            icon: const Icon(Icons.add),
            label: const Text('Tahun baru'),
          )
        : null,
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncList<AcademicYear>(
        state: _state,
        retry: _reload,
        builder: (items) => ListView.builder(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(item.name),
                subtitle: Text('${item.startsOn} – ${item.endsOn}'),
                trailing: item.isCurrent
                    ? (widget.canManage
                          ? null
                          : const Chip(label: Text('Aktif')))
                    : TextButton(
                        onPressed: () => _makeCurrent(item),
                        child: const Text('Jadikan aktif'),
                      ),
              ),
            );
          },
        ),
      ),
    ),
  );
}

class FormFieldSpec {
  const FormFieldSpec.text({
    required this.key,
    required this.label,
    this.hint,
    this.keyboard,
    this.initial = '',
  }) : options = null;

  const FormFieldSpec.dropdown({
    required this.key,
    required this.label,
    required this.options,
    this.initial,
  }) : hint = null,
       keyboard = null;

  final String key;
  final String label;
  final String? hint;
  final TextInputType? keyboard;
  final String? initial;
  // Dropdown: daftar (value, label). Teks: null.
  final List<(String, String)>? options;
}

/// Form sheet generik yang memiliki controller-nya sendiri; controller baru
/// dibuang setelah route sheet benar-benar dihancurkan.
class InlineFormSheet extends ConsumerStatefulWidget {
  const InlineFormSheet({
    super.key,
    required this.title,
    required this.fields,
    required this.submitLabel,
    required this.onSubmit,
    this.note,
  });

  final String title;
  final List<FormFieldSpec> fields;
  final String submitLabel;
  final Future<void> Function(Map<String, String> values) onSubmit;
  final String? note;

  @override
  ConsumerState<InlineFormSheet> createState() => _InlineFormSheetState();
}

class _InlineFormSheetState extends ConsumerState<InlineFormSheet> {
  late final Map<String, TextEditingController> _controllers = {
    for (final field in widget.fields)
      if (field.options == null)
        field.key: TextEditingController(text: field.initial ?? ''),
  };
  late final Map<String, String?> _selections = {
    for (final field in widget.fields)
      if (field.options != null) field.key: field.initial,
  };
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _submit() async {
    final values = <String, String>{
      for (final field in widget.fields)
        field.key: field.options == null
            ? (_controllers[field.key]?.text.trim() ?? '')
            : (_selections[field.key] ?? ''),
    };
    for (final field in widget.fields) {
      if (values[field.key]!.isEmpty) {
        setState(() => _error = '${field.label} wajib diisi.');
        return;
      }
    }
    setState(() {
      _error = null;
      _saving = true;
    });
    try {
      await widget.onSubmit(values);
      if (mounted) Navigator.pop(context, true);
    } catch (failure) {
      if (mounted) {
        setState(() {
          _saving = false;
          _error = apiMessage(failure);
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) => FormSheet(
    title: widget.title,
    error: _error,
    saving: _saving,
    onSubmit: _submit,
    submitLabel: widget.submitLabel,
    children: [
      if (widget.note != null) ...[
        Text(widget.note!),
        const SizedBox(height: 8),
      ],
      for (final field in widget.fields)
        if (field.options == null)
          FormFieldInput(
            label: field.label,
            controller: _controllers[field.key]!,
            keyboard: field.keyboard,
            hint: field.hint,
          )
        else
          DropdownButtonFormField<String>(
            initialValue: _selections[field.key],
            isExpanded: true,
            decoration: InputDecoration(labelText: field.label),
            items: [
              for (final (value, label) in field.options!)
                DropdownMenuItem(value: value, child: Text(label)),
            ],
            onChanged: (value) =>
                setState(() => _selections[field.key] = value),
          ),
    ],
  );
}

class _AcademicYearForm extends ConsumerStatefulWidget {
  const _AcademicYearForm({
    required this.initiallyCurrent,
    required this.onSubmit,
  });

  final bool initiallyCurrent;
  final Future<void> Function(Map<String, dynamic>) onSubmit;

  @override
  ConsumerState<_AcademicYearForm> createState() => _AcademicYearFormState();
}

class _AcademicYearFormState extends ConsumerState<_AcademicYearForm> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _starts = TextEditingController();
  final TextEditingController _ends = TextEditingController();
  late bool _isCurrent = widget.initiallyCurrent;
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    _name.dispose();
    _starts.dispose();
    _ends.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_name.text.trim().isEmpty ||
        _starts.text.trim().isEmpty ||
        _ends.text.trim().isEmpty) {
      setState(() => _error = 'Semua kolom wajib diisi.');
      return;
    }
    setState(() {
      _error = null;
      _saving = true;
    });
    try {
      await widget.onSubmit({
        'name': _name.text.trim(),
        'starts_on': _starts.text.trim(),
        'ends_on': _ends.text.trim(),
        'is_current': _isCurrent,
      });
      if (mounted) Navigator.pop(context, true);
    } catch (failure) {
      if (mounted) {
        setState(() {
          _saving = false;
          _error = apiMessage(failure);
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) => FormSheet(
    title: 'Tahun ajaran baru',
    error: _error,
    saving: _saving,
    onSubmit: _submit,
    children: [
      FormFieldInput(label: 'Nama', controller: _name, hint: '2026/2027'),
      FormFieldInput(
        label: 'Mulai (YYYY-MM-DD)',
        controller: _starts,
        hint: '2026-07-01',
      ),
      FormFieldInput(
        label: 'Selesai (YYYY-MM-DD)',
        controller: _ends,
        hint: '2027-06-30',
      ),
      SwitchListTile(
        value: _isCurrent,
        onChanged: (value) => setState(() => _isCurrent = value),
        title: const Text('Jadikan tahun aktif'),
        contentPadding: EdgeInsets.zero,
      ),
    ],
  );
}

class _AsyncList<T> extends StatelessWidget {
  const _AsyncList({
    required this.state,
    required this.retry,
    required this.builder,
  });

  final LoadState<List<T>> state;
  final Future<void> Function() retry;
  final Widget Function(List<T> items) builder;

  @override
  Widget build(BuildContext context) => AsyncBody<List<T>>(
    state: state,
    retry: retry,
    // ScrollView tetap diberikan saat kosong agar RefreshIndicator bekerja.
    emptyLabel: '',
    builder: (items) => items.isEmpty
        ? ListView(
            children: const [
              SizedBox(height: 120),
              Center(child: Text('Belum ada data.')),
            ],
          )
        : builder(items),
  );
}

// ---------------------------------------------------------------------------
// Kelas
// ---------------------------------------------------------------------------

class SchoolClassesScreen extends ConsumerStatefulWidget {
  const SchoolClassesScreen({
    super.key,
    required this.schoolId,
    required this.canManage,
  });

  final String schoolId;
  final bool canManage;

  @override
  ConsumerState<SchoolClassesScreen> createState() =>
      _SchoolClassesScreenState();
}

class _SchoolClassesScreenState extends ConsumerState<SchoolClassesScreen> {
  LoadState<List<AcademicYear>> _years = const LoadState(loading: true);
  LoadState<List<SchoolClass>> _classes = const LoadState(loading: true);
  String _yearId = '';

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    setState(() {
      _years = LoadState<List<AcademicYear>>.busy();
      _classes = LoadState<List<SchoolClass>>.busy();
    });
    final repository = ref.read(schoolAdminRepositoryProvider);
    try {
      final years = await repository.academicYears(widget.schoolId);
      if (!mounted) return;
      final preferred = _yearId.isNotEmpty
          ? _yearId
          : ((years.where((item) => item.isCurrent).firstOrNull ??
                        years.firstOrNull)
                    ?.id ??
                '');
      setState(() {
        _years = LoadState<List<AcademicYear>>.value(years);
        _yearId = preferred;
      });
      final classes = await repository.classes(
        widget.schoolId,
        academicYearId: preferred,
      );
      if (!mounted) return;
      setState(() => _classes = LoadState<List<SchoolClass>>.value(classes));
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _classes = LoadState<List<SchoolClass>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _selectYear(String value) async {
    setState(() {
      _yearId = value;
      _classes = LoadState<List<SchoolClass>>.busy();
    });
    try {
      final classes = await ref
          .read(schoolAdminRepositoryProvider)
          .classes(widget.schoolId, academicYearId: value);
      if (!mounted) return;
      setState(() => _classes = LoadState<List<SchoolClass>>.value(classes));
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _classes = LoadState<List<SchoolClass>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _create() async {
    final years = _years.data ?? const <AcademicYear>[];
    if (years.isEmpty) {
      notify(context, 'Buat tahun ajaran terlebih dahulu.');
      return;
    }
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => InlineFormSheet(
        title: 'Kelas baru',
        fields: [
          FormFieldSpec.dropdown(
            key: 'year',
            label: 'Tahun ajaran',
            options: [for (final year in years) (year.id, year.name)],
            initial: _yearId.isEmpty ? years.first.id : _yearId,
          ),
          const FormFieldSpec.text(
            key: 'name',
            label: 'Nama kelas',
            hint: 'IX-A',
          ),
          const FormFieldSpec.text(
            key: 'grade',
            label: 'Tingkat',
            hint: '9',
            keyboard: TextInputType.number,
          ),
        ],
        submitLabel: 'Simpan',
        onSubmit: (values) => ref
            .read(schoolAdminRepositoryProvider)
            .createClass(
              widget.schoolId,
              academicYearId: values['year']!,
              name: values['name']!,
              gradeLevel: values['grade']!,
            ),
      ),
    );
    if (saved == true) await _bootstrap();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Kelas / rombel')),
    floatingActionButton: widget.canManage
        ? FloatingActionButton.extended(
            onPressed: _create,
            icon: const Icon(Icons.add),
            label: const Text('Kelas baru'),
          )
        : null,
    body: RefreshIndicator(
      onRefresh: _bootstrap,
      child: Column(
        children: [
          if ((_years.data ?? const []).isNotEmpty)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
              child: DropdownButtonFormField<String>(
                initialValue: _yearId.isEmpty ? null : _yearId,
                decoration: const InputDecoration(labelText: 'Tahun ajaran'),
                items: [
                  for (final year in _years.data!)
                    DropdownMenuItem(
                      value: year.id,
                      child: Text(
                        year.isCurrent ? '${year.name} (aktif)' : year.name,
                      ),
                    ),
                ],
                onChanged: (value) => value == null ? null : _selectYear(value),
              ),
            ),
          Expanded(
            child: _AsyncList<SchoolClass>(
              state: _classes,
              retry: _bootstrap,
              builder: (items) => ListView.builder(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
                itemCount: items.length,
                itemBuilder: (context, index) {
                  final item = items[index];
                  return Card(
                    margin: const EdgeInsets.only(bottom: 8),
                    child: ListTile(
                      title: Text(item.name),
                      subtitle: Text('Tingkat ${item.gradeLevel}'),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: () => Navigator.push(
                        context,
                        MaterialPageRoute<void>(
                          builder: (_) => ClassAssignmentsScreen(
                            schoolId: widget.schoolId,
                            classId: item.id,
                            className: item.name,
                            canManage: widget.canManage,
                          ),
                        ),
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
        ],
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Penugasan kelas
// ---------------------------------------------------------------------------

class ClassAssignmentsScreen extends ConsumerStatefulWidget {
  const ClassAssignmentsScreen({
    super.key,
    required this.schoolId,
    required this.classId,
    required this.className,
    required this.canManage,
  });

  final String schoolId;
  final String classId;
  final String className;
  final bool canManage;

  @override
  ConsumerState<ClassAssignmentsScreen> createState() =>
      _ClassAssignmentsScreenState();
}

class _ClassAssignmentsScreenState
    extends ConsumerState<ClassAssignmentsScreen> {
  LoadState<ClassAssignments> _state = const LoadState(loading: true);
  List<SchoolMember> _allStudents = const [];
  List<SchoolMember> _allTeachers = const [];
  List<SchoolSubject> _subjects = const [];

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<ClassAssignments>.busy());
    final repository = ref.read(schoolAdminRepositoryProvider);
    try {
      final assignments = await repository.assignments(
        widget.schoolId,
        widget.classId,
      );
      final members = await repository.members(widget.schoolId);
      final subjects = await repository.subjects(widget.schoolId);
      if (!mounted) return;
      setState(() {
        _allStudents = members
            .where((item) => item.role == 'student')
            .toList(growable: false);
        _allTeachers = members
            .where((item) => item.role == 'teacher')
            .toList(growable: false);
        _subjects = subjects;
        _state = LoadState<ClassAssignments>.value(assignments);
      });
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<ClassAssignments>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _assignStudent() async {
    final assigned = {
      for (final item in _state.data?.students ?? const []) item.userId,
    };
    final candidates = _allStudents
        .where((item) => !assigned.contains(item.userId))
        .toList(growable: false);
    if (candidates.isEmpty) {
      notify(context, 'Semua siswa aktif sudah terdaftar di kelas ini.');
      return;
    }
    SchoolMember? picked;
    final ok = await openFormSheet(
      context,
      builder: (sheetContext) => StatefulBuilder(
        builder: (context, setLocal) => FormSheet(
          title: 'Tambahkan siswa ke kelas',
          error: null,
          saving: false,
          children: [
            DropdownButtonFormField<String>(
              decoration: const InputDecoration(labelText: 'Siswa'),
              items: [
                for (final item in candidates)
                  DropdownMenuItem(
                    value: item.userId,
                    child: Text(
                      '${item.name.isEmpty ? item.email : item.name} · ${item.email}',
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
              ],
              onChanged: (value) => setLocal(
                () => picked = candidates.firstWhere((e) => e.userId == value),
              ),
            ),
            FilledButton.tonal(
              onPressed: picked == null
                  ? null
                  : () async {
                      try {
                        await ref
                            .read(schoolAdminRepositoryProvider)
                            .assignStudent(
                              widget.schoolId,
                              widget.classId,
                              picked!.userId,
                            );
                        if (sheetContext.mounted) {
                          Navigator.pop(sheetContext, true);
                        }
                      } catch (error) {
                        if (sheetContext.mounted) {
                          notify(sheetContext, apiMessage(error));
                        }
                      }
                    },
              child: const Text('Tugaskan'),
            ),
          ],
        ),
      ),
    );
    if (ok == true) {
      if (!mounted) return;
      notify(context, 'Siswa ditugaskan ke kelas.');
      await _reload();
    }
  }

  Future<void> _assignTeacher() async {
    if (_subjects.isEmpty || _allTeachers.isEmpty) {
      notify(context, 'Butuh minimal satu guru dan satu mata pelajaran.');
      return;
    }
    String? teacherId;
    String? subjectId;
    final ok = await openFormSheet(
      context,
      builder: (sheetContext) => StatefulBuilder(
        builder: (context, setLocal) => FormSheet(
          title: 'Tugaskan guru ke kelas',
          error: null,
          saving: false,
          children: [
            DropdownButtonFormField<String>(
              decoration: const InputDecoration(labelText: 'Guru'),
              items: [
                for (final item in _allTeachers)
                  DropdownMenuItem(
                    value: item.userId,
                    child: Text(
                      item.name.isEmpty ? item.email : item.name,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
              ],
              onChanged: (value) => setLocal(() => teacherId = value),
            ),
            DropdownButtonFormField<String>(
              decoration: const InputDecoration(labelText: 'Mata pelajaran'),
              items: [
                for (final item in _subjects)
                  DropdownMenuItem(
                    value: item.id,
                    child: Text('${item.code} · ${item.name}'),
                  ),
              ],
              onChanged: (value) => setLocal(() => subjectId = value),
            ),
            FilledButton.tonal(
              onPressed: teacherId == null || subjectId == null
                  ? null
                  : () async {
                      try {
                        await ref
                            .read(schoolAdminRepositoryProvider)
                            .assignTeacher(
                              widget.schoolId,
                              widget.classId,
                              teacherId!,
                              subjectId!,
                            );
                        if (sheetContext.mounted) {
                          Navigator.pop(sheetContext, true);
                        }
                      } catch (error) {
                        if (sheetContext.mounted) {
                          notify(sheetContext, apiMessage(error));
                        }
                      }
                    },
              child: const Text('Tugaskan'),
            ),
          ],
        ),
      ),
    );
    if (ok == true) {
      if (!mounted) return;
      notify(context, 'Guru ditugaskan.');
      await _reload();
    }
  }

  @override
  Widget build(BuildContext context) => DefaultTabController(
    length: 2,
    child: Scaffold(
      appBar: AppBar(
        title: Text('Penugasan · ${widget.className}'),
        bottom: const TabBar(
          tabs: [
            Tab(text: 'Siswa'),
            Tab(text: 'Guru'),
          ],
        ),
      ),
      floatingActionButton: widget.canManage
          ? Builder(
              builder: (context) => FloatingActionButton.extended(
                onPressed: () {
                  if (DefaultTabController.of(context).index == 0) {
                    _assignStudent();
                  } else {
                    _assignTeacher();
                  }
                },
                icon: const Icon(Icons.add),
                label: const Text('Tugaskan'),
              ),
            )
          : null,
      body: RefreshIndicator(
        onRefresh: _reload,
        child: AsyncBody<ClassAssignments>(
          state: _state,
          retry: _reload,
          builder: (data) => TabBarView(
            children: [
              _people(
                data.students,
                (item) => item.status == 'active' ? 'Aktif' : item.status,
              ),
              _people(
                data.teachers
                    .map(
                      (item) => SchoolMember(
                        id: item.id,
                        userId: item.userId,
                        name: item.name,
                        email: item.subjectName,
                        role: 'teacher',
                        status: 'active',
                      ),
                    )
                    .toList(growable: false),
                (item) => item.email,
              ),
            ],
          ),
        ),
      ),
    ),
  );

  Widget _people(
    List<SchoolMember> items,
    String Function(SchoolMember) label,
  ) => items.isEmpty
      ? ListView(
          children: const [
            SizedBox(height: 120),
            Center(child: Text('Belum ada data.')),
          ],
        )
      : ListView.builder(
          padding: const EdgeInsets.all(16),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(item.name.isEmpty ? item.userId : item.name),
                subtitle: Text(label(item)),
              ),
            );
          },
        );
}

// ---------------------------------------------------------------------------
// Mata pelajaran
// ---------------------------------------------------------------------------

class SchoolSubjectsScreen extends ConsumerStatefulWidget {
  const SchoolSubjectsScreen({
    super.key,
    required this.schoolId,
    required this.canManage,
  });

  final String schoolId;
  final bool canManage;

  @override
  ConsumerState<SchoolSubjectsScreen> createState() =>
      _SchoolSubjectsScreenState();
}

class _SchoolSubjectsScreenState extends ConsumerState<SchoolSubjectsScreen> {
  LoadState<List<SchoolSubject>> _state = const LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<List<SchoolSubject>>.busy());
    try {
      final items = await ref
          .read(schoolAdminRepositoryProvider)
          .subjects(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState<List<SchoolSubject>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _state = LoadState<List<SchoolSubject>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _create() async {
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => InlineFormSheet(
        title: 'Mata pelajaran baru',
        fields: const [
          FormFieldSpec.text(key: 'code', label: 'Kode', hint: 'MTK'),
          FormFieldSpec.text(key: 'name', label: 'Nama', hint: 'Matematika'),
        ],
        submitLabel: 'Simpan',
        onSubmit: (values) => ref
            .read(schoolAdminRepositoryProvider)
            .createSubject(
              widget.schoolId,
              code: values['code']!.toUpperCase(),
              name: values['name']!,
            ),
      ),
    );
    if (saved == true) await _reload();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Mata pelajaran')),
    floatingActionButton: widget.canManage
        ? FloatingActionButton.extended(
            onPressed: _create,
            icon: const Icon(Icons.add),
            label: const Text('Mapel baru'),
          )
        : null,
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncList<SchoolSubject>(
        state: _state,
        retry: _reload,
        builder: (items) => ListView.builder(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(item.name),
                subtitle: Text(item.code),
                trailing: Text(item.isActive ? 'Aktif' : 'Nonaktif'),
              ),
            );
          },
        ),
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Anggota sekolah
// ---------------------------------------------------------------------------

class SchoolMembersScreen extends ConsumerStatefulWidget {
  const SchoolMembersScreen({
    super.key,
    required this.schoolId,
    required this.canManage,
  });

  final String schoolId;
  final bool canManage;

  @override
  ConsumerState<SchoolMembersScreen> createState() =>
      _SchoolMembersScreenState();
}

class _SchoolMembersScreenState extends ConsumerState<SchoolMembersScreen> {
  LoadState<List<SchoolMember>> _state = const LoadState(loading: true);
  String _query = '';
  String _role = '';
  String _status = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<List<SchoolMember>>.busy());
    try {
      final items = await ref
          .read(schoolAdminRepositoryProvider)
          .members(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState<List<SchoolMember>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<List<SchoolMember>>.failure(apiMessage(error)),
      );
    }
  }

  List<SchoolMember> _visible(List<SchoolMember> items) {
    final needle = _query.trim().toLowerCase();
    return items
        .where((item) {
          if (_role.isNotEmpty && item.role != _role) return false;
          if (_status.isNotEmpty && item.status != _status) return false;
          if (needle.isEmpty) return true;
          return '${item.name} ${item.email}'.toLowerCase().contains(needle);
        })
        .toList(growable: false);
  }

  Future<void> _toggle(SchoolMember member) async {
    final next = member.isActive ? 'suspended' : 'active';
    final label = member.name.isEmpty ? member.email : member.name;
    final message = next == 'suspended'
        ? 'Tangguhkan $label? CBT yang sedang berjalan tetap dapat diselesaikan.'
        : 'Aktifkan kembali $label? Kapasitas sekolah akan diperiksa.';
    if (!await confirmDialog(context, message)) return;
    setState(() => _busy = true);
    try {
      await ref
          .read(schoolAdminRepositoryProvider)
          .setMemberStatus(widget.schoolId, member.id, next);
      if (!mounted) return;
      notify(
        context,
        next == 'active'
            ? 'Keanggotaan diaktifkan.'
            : 'Keanggotaan ditangguhkan.',
      );
      await _reload();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Anggota sekolah')),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: AsyncBody<List<SchoolMember>>(
        state: _state,
        retry: _reload,
        builder: (all) {
          final items = _visible(all);
          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              TextField(
                decoration: const InputDecoration(
                  labelText: 'Cari nama atau email',
                  prefixIcon: Icon(Icons.search),
                ),
                onChanged: (value) => setState(() => _query = value),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  Expanded(
                    child: DropdownButtonFormField<String>(
                      initialValue: _role,
                      isExpanded: true,
                      decoration: const InputDecoration(labelText: 'Peran'),
                      items: const [
                        DropdownMenuItem(value: '', child: Text('Semua peran')),
                        DropdownMenuItem(
                          value: 'student',
                          child: Text('Siswa'),
                        ),
                        DropdownMenuItem(value: 'teacher', child: Text('Guru')),
                        DropdownMenuItem(
                          value: 'principal',
                          child: Text('Kepala sekolah'),
                        ),
                        DropdownMenuItem(
                          value: 'operator',
                          child: Text('Operator'),
                        ),
                      ],
                      onChanged: (value) => setState(() => _role = value ?? ''),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: DropdownButtonFormField<String>(
                      initialValue: _status,
                      isExpanded: true,
                      decoration: const InputDecoration(labelText: 'Status'),
                      items: const [
                        DropdownMenuItem(
                          value: '',
                          child: Text('Semua status'),
                        ),
                        DropdownMenuItem(value: 'active', child: Text('Aktif')),
                        DropdownMenuItem(
                          value: 'suspended',
                          child: Text('Ditangguhkan'),
                        ),
                      ],
                      onChanged: (value) =>
                          setState(() => _status = value ?? ''),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              if (items.isEmpty)
                const Padding(
                  padding: EdgeInsets.all(24),
                  child: Text('Tidak ada anggota yang cocok.'),
                ),
              for (final item in items)
                Card(
                  margin: const EdgeInsets.only(bottom: 8),
                  child: ListTile(
                    title: Text(item.name.isEmpty ? '—' : item.name),
                    subtitle: Text(
                      '${item.email}\n${item.role} · ${item.isActive ? "Aktif" : "Ditangguhkan"}',
                    ),
                    isThreeLine: true,
                    trailing: widget.canManage && item.canToggle
                        ? FilledButton.tonal(
                            onPressed: _busy ? null : () => _toggle(item),
                            child: Text(
                              item.isActive ? 'Tangguhkan' : 'Aktifkan',
                            ),
                          )
                        : null,
                  ),
                ),
            ],
          );
        },
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Panduan mulai
// ---------------------------------------------------------------------------

class SchoolOnboardingScreen extends ConsumerStatefulWidget {
  const SchoolOnboardingScreen({super.key, required this.schoolId});
  final String schoolId;

  @override
  ConsumerState<SchoolOnboardingScreen> createState() =>
      _SchoolOnboardingScreenState();
}

class _SchoolOnboardingScreenState
    extends ConsumerState<SchoolOnboardingScreen> {
  LoadState<OnboardingStatus> _state = const LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<OnboardingStatus>.busy());
    try {
      final value = await ref
          .read(schoolAdminRepositoryProvider)
          .onboarding(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState<OnboardingStatus>.value(value));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<OnboardingStatus>.failure(apiMessage(error)),
      );
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Panduan mulai')),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: AsyncBody<OnboardingStatus>(
        state: _state,
        retry: _reload,
        builder: (value) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            LinearProgressIndicator(
              value: value.total == 0 ? 0 : value.completed / value.total,
              minHeight: 8,
              borderRadius: BorderRadius.circular(4),
            ),
            const SizedBox(height: 8),
            Text('${value.completed} dari ${value.total} langkah selesai.'),
            const SizedBox(height: 16),
            for (final step in value.steps)
              Card(
                margin: const EdgeInsets.only(bottom: 8),
                child: ListTile(
                  leading: Icon(
                    step.done
                        ? Icons.check_circle
                        : Icons.radio_button_unchecked,
                    color: step.done ? Colors.green : Colors.grey,
                  ),
                  title: Text(step.label),
                  subtitle: step.count > 0 ? Text('${step.count} data') : null,
                ),
              ),
          ],
        ),
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Identitas & domain
// ---------------------------------------------------------------------------

class SchoolBrandingScreen extends ConsumerStatefulWidget {
  const SchoolBrandingScreen({
    super.key,
    required this.schoolId,
    required this.schoolName,
    required this.canManage,
  });

  final String schoolId;
  final String schoolName;
  final bool canManage;

  @override
  ConsumerState<SchoolBrandingScreen> createState() =>
      _SchoolBrandingScreenState();
}

class _SchoolBrandingScreenState extends ConsumerState<SchoolBrandingScreen> {
  LoadState<List<SchoolDomainRow>> _domains = const LoadState(loading: true);
  late final TextEditingController _name = TextEditingController(
    text: widget.schoolName,
  );
  final TextEditingController _slug = TextEditingController();
  final TextEditingController _color = TextEditingController(text: '#00a894');
  bool _tenantOnly = false;
  bool _savingBranding = false;
  String? _brandingError;

  @override
  void initState() {
    super.initState();
    _reloadDomains();
  }

  @override
  void dispose() {
    _name.dispose();
    _slug.dispose();
    _color.dispose();
    super.dispose();
  }

  Future<void> _reloadDomains() async {
    setState(() => _domains = LoadState<List<SchoolDomainRow>>.busy());
    try {
      final items = await ref
          .read(schoolAdminRepositoryProvider)
          .domains(widget.schoolId);
      if (!mounted) return;
      setState(() => _domains = LoadState<List<SchoolDomainRow>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _domains = LoadState<List<SchoolDomainRow>>.failure(
          apiMessage(error),
        ),
      );
    }
  }

  Future<void> _saveBranding() async {
    setState(() {
      _savingBranding = true;
      _brandingError = null;
    });
    try {
      await ref
          .read(schoolAdminRepositoryProvider)
          .updateBranding(
            widget.schoolId,
            name: _name.text.trim(),
            slug: _slug.text.trim(),
            logoUrl: '',
            primaryColor: _color.text.trim(),
          );
      if (!mounted) return;
      notify(context, 'Identitas sekolah disimpan.');
    } catch (error) {
      if (mounted) setState(() => _brandingError = apiMessage(error));
    } finally {
      if (mounted) setState(() => _savingBranding = false);
    }
  }

  Future<void> _toggleMode(bool value) async {
    try {
      await ref
          .read(schoolAdminRepositoryProvider)
          .setQuestionBankMode(widget.schoolId, value);
      if (!mounted) return;
      setState(() => _tenantOnly = value);
      notify(
        context,
        value
            ? 'Bank soal kini hanya tampil di internal sekolah.'
            : 'Bank soal kembali tampil di katalog platform.',
      );
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  Future<void> _addDomain() async {
    final added = await openFormSheet(
      context,
      builder: (sheetContext) => InlineFormSheet(
        title: 'Domain sendiri',
        note:
            'Arahkan DNS domain ke server platform. Domain hanya dapat dipakai '
            'satu sekolah dan memerlukan langganan aktif.',
        fields: const [
          FormFieldSpec.text(
            key: 'domain',
            label: 'Domain',
            hint: 'belajar.sekolahmu.sch.id',
          ),
        ],
        submitLabel: 'Tambah',
        onSubmit: (values) {
          final value = values['domain']!;
          if (!value.contains('.') || value.startsWith('-')) {
            throw const ApiFailure('Format domain tidak valid.');
          }
          return ref
              .read(schoolAdminRepositoryProvider)
              .addDomain(widget.schoolId, value);
        },
      ),
    );
    if (added == true) await _reloadDomains();
  }

  Future<void> _removeDomain(SchoolDomainRow row) async {
    if (!await confirmDialog(
      context,
      'Hapus ${row.domain}? Portal dengan domain itu berhenti bekerja.',
    )) {
      return;
    }
    try {
      await ref
          .read(schoolAdminRepositoryProvider)
          .removeDomain(widget.schoolId, row.id);
      if (!mounted) return;
      notify(context, 'Domain dihapus.');
      await _reloadDomains();
    } catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Identitas & domain')),
    body: ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (!widget.canManage)
          const Card(
            child: ListTile(
              title: Text('Hanya melihat'),
              subtitle: Text(
                'Perubahan identitas dan domain dikelola operator sekolah.',
              ),
            ),
          ),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const Text(
                  'Identitas sekolah',
                  style: TextStyle(fontWeight: FontWeight.bold),
                ),
                FormFieldInput(label: 'Nama sekolah', controller: _name),
                FormFieldInput(
                  label: 'Slug portal (opsional)',
                  controller: _slug,
                  hint: 'sd-nusantara',
                ),
                FormFieldInput(
                  label: 'Warna utama',
                  controller: _color,
                  hint: '#00a894',
                ),
                if (_brandingError != null)
                  Text(
                    _brandingError!,
                    style: const TextStyle(color: Colors.redAccent),
                  ),
                FilledButton(
                  onPressed: widget.canManage && !_savingBranding
                      ? _saveBranding
                      : null,
                  child: Text(
                    _savingBranding ? 'Menyimpan...' : 'Simpan identitas',
                  ),
                ),
              ],
            ),
          ),
        ),
        Card(
          margin: const EdgeInsets.only(top: 12),
          child: SwitchListTile(
            value: _tenantOnly,
            onChanged: widget.canManage ? _toggleMode : null,
            title: const Text('Bank soal hanya internal sekolah'),
            subtitle: const Text(
              'Paket guru tidak tampil di katalog platform dan tidak dapat '
              'dibeli di luar sekolah.',
            ),
          ),
        ),
        const SizedBox(height: 16),
        const Text(
          'Domain sendiri',
          style: TextStyle(fontWeight: FontWeight.bold),
        ),
        const SizedBox(height: 8),
        AsyncBody<List<SchoolDomainRow>>(
          state: _domains,
          retry: _reloadDomains,
          emptyLabel: 'Belum ada domain khusus.',
          builder: (items) => Column(
            children: [
              for (final row in items)
                Card(
                  margin: const EdgeInsets.only(bottom: 8),
                  child: ListTile(
                    title: Text(row.domain),
                    trailing: widget.canManage
                        ? IconButton(
                            onPressed: () => _removeDomain(row),
                            icon: const Icon(Icons.delete_outline),
                          )
                        : null,
                  ),
                ),
            ],
          ),
        ),
        if (widget.canManage)
          FilledButton.tonalIcon(
            onPressed: _addDomain,
            icon: const Icon(Icons.add),
            label: const Text('Tambah domain'),
          ),
      ],
    ),
  );
}

// ---------------------------------------------------------------------------
// Audit
// ---------------------------------------------------------------------------

class SchoolAuditScreen extends ConsumerStatefulWidget {
  const SchoolAuditScreen({super.key, required this.schoolId});
  final String schoolId;

  @override
  ConsumerState<SchoolAuditScreen> createState() => _SchoolAuditScreenState();
}

class _SchoolAuditScreenState extends ConsumerState<SchoolAuditScreen> {
  LoadState<List<AuditEntry>> _state = const LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = LoadState<List<AuditEntry>>.busy());
    try {
      final items = await ref
          .read(schoolAdminRepositoryProvider)
          .audit(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState<List<AuditEntry>>.value(items));
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _state = LoadState<List<AuditEntry>>.failure(apiMessage(error)),
      );
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Audit log')),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncList<AuditEntry>(
        state: _state,
        retry: _reload,
        builder: (items) => ListView.builder(
          padding: const EdgeInsets.all(16),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(item.action),
                subtitle: Text(
                  '${item.entityType}\n${item.actorEmail} · ${item.createdAt}',
                ),
                isThreeLine: true,
              ),
            );
          },
        ),
      ),
    ),
  );
}
