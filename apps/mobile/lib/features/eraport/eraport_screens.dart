import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import '../school/school_admin_repository.dart';
import 'eraport_repository.dart';

/// Daftar periode rapor + buat periode baru.
class ReportPeriodsScreen extends ConsumerStatefulWidget {
  const ReportPeriodsScreen({super.key, required this.schoolId});
  final String schoolId;

  @override
  ConsumerState<ReportPeriodsScreen> createState() =>
      _ReportPeriodsScreenState();
}

class _ReportPeriodsScreenState extends ConsumerState<ReportPeriodsScreen> {
  LoadState<List<ReportPeriod>> _state = const LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await ref
          .read(eReportRepositoryProvider)
          .periods(widget.schoolId);
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _createPeriod() async {
    List<AcademicYear> years = const [];
    try {
      years = await ref
          .read(schoolAdminRepositoryProvider)
          .academicYears(widget.schoolId);
    } on Object {
      if (mounted) notify(context, 'Tahun ajaran gagal dimuat.');
      return;
    }
    if (!mounted) return;
    final created = await openFormSheet(
      context,
      builder: (sheetContext) =>
          _PeriodForm(years: years, schoolId: widget.schoolId),
    );
    if (created == true) {
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Periode Rapor')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: _createPeriod,
      icon: const Icon(Icons.add),
      label: const Text('Periode'),
    ),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<List<ReportPeriod>>(
        state: _state,
        retry: _load,
        emptyLabel: 'Belum ada periode. Buat periode dulu sebelum rapor.',
        builder: (items) => ListView.builder(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.fromLTRB(12, 12, 12, 84),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final period = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                leading: Icon(
                  period.status == 'active'
                      ? Icons.calendar_today
                      : Icons.calendar_today_outlined,
                ),
                title: Text(period.name),
                subtitle: Text(
                  '${period.semesterLabel} · ${period.status}'
                  '${period.startsOn.isEmpty ? '' : '\n${period.startsOn} s.d. ${period.endsOn}'}',
                ),
                isThreeLine: period.startsOn.isNotEmpty,
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute<void>(
                    builder: (_) => ReportCardsScreen(
                      schoolId: widget.schoolId,
                      period: period,
                    ),
                  ),
                ),
              ),
            );
          },
        ),
      ),
    ),
  );
}

class _PeriodForm extends ConsumerStatefulWidget {
  const _PeriodForm({required this.years, required this.schoolId});
  final List<AcademicYear> years;
  final String schoolId;

  @override
  ConsumerState<_PeriodForm> createState() => _PeriodFormState();
}

class _PeriodFormState extends ConsumerState<_PeriodForm> {
  final _name = TextEditingController();
  final _starts = TextEditingController();
  final _ends = TextEditingController();
  String? _yearId;
  String _semester = 'ganjil';
  String? _error;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    final current = widget.years.where((y) => y.isCurrent).firstOrNull;
    _yearId = (current ?? widget.years.firstOrNull)?.id;
  }

  @override
  void dispose() {
    _name.dispose();
    _starts.dispose();
    _ends.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      if (_yearId == null || _name.text.trim().isEmpty) {
        throw const ApiFailure('Pilih tahun ajaran dan isi nama periode.');
      }
      await ref
          .read(eReportRepositoryProvider)
          .createPeriod(
            widget.schoolId,
            academicYearId: _yearId!,
            name: _name.text.trim(),
            semester: _semester,
            startsOn: _starts.text.trim(),
            endsOn: _ends.text.trim(),
          );
      if (mounted) Navigator.pop(context, true);
    } on Object catch (error) {
      if (mounted) {
        setState(() {
          _saving = false;
          _error = apiMessage(error);
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) => FormSheet(
    title: 'Periode rapor baru',
    error: _error,
    saving: _saving,
    onSubmit: _submit,
    children: [
      DropdownButtonFormField<String>(
        initialValue: _yearId,
        isExpanded: true,
        decoration: const InputDecoration(labelText: 'Tahun ajaran'),
        items: [
          for (final year in widget.years)
            DropdownMenuItem(value: year.id, child: Text(year.name)),
        ],
        onChanged: (value) => setState(() => _yearId = value),
      ),
      FormFieldInput(label: 'Nama periode', controller: _name),
      DropdownButtonFormField<String>(
        initialValue: _semester,
        isExpanded: true,
        decoration: const InputDecoration(labelText: 'Semester'),
        items: const [
          DropdownMenuItem(value: 'ganjil', child: Text('Ganjil')),
          DropdownMenuItem(value: 'genap', child: Text('Genap')),
        ],
        onChanged: (value) => setState(() => _semester = value ?? 'ganjil'),
      ),
      FormFieldInput(
        label: 'Mulai (YYYY-MM-DD, opsional)',
        controller: _starts,
      ),
      FormFieldInput(
        label: 'Selesai (YYYY-MM-DD, opsional)',
        controller: _ends,
      ),
    ],
  );
}

/// Daftar kartu rapor per periode + generate + buka detail.
class ReportCardsScreen extends ConsumerStatefulWidget {
  const ReportCardsScreen({
    super.key,
    required this.schoolId,
    required this.period,
  });

  final String schoolId;
  final ReportPeriod period;

  @override
  ConsumerState<ReportCardsScreen> createState() => _ReportCardsScreenState();
}

class _ReportCardsScreenState extends ConsumerState<ReportCardsScreen> {
  LoadState<List<ReportCard>> _state = const LoadState(loading: true);
  List<SchoolClass> _classes = const [];

  @override
  void initState() {
    super.initState();
    _load();
    _loadClasses();
  }

  Future<void> _loadClasses() async {
    try {
      final classes = await ref
          .read(schoolAdminRepositoryProvider)
          .classes(widget.schoolId, academicYearId: '');
      if (mounted) setState(() => _classes = classes);
    } on Object {
      // Generate hanya opsional bila kelas gagal dimuat.
    }
  }

  Future<void> _load() async {
    setState(() => _state = LoadState(data: _state.data, loading: true));
    try {
      final items = await ref
          .read(eReportRepositoryProvider)
          .cards(widget.schoolId, widget.period.id);
      if (!mounted) return;
      setState(() => _state = LoadState.value(items));
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _state = LoadState.failure(apiMessage(error)));
    }
  }

  Future<void> _generate() async {
    if (_classes.isEmpty) {
      notify(context, 'Kelas belum tersedia.');
      return;
    }
    final picked = await showDialog<SchoolClass>(
      context: context,
      builder: (context) => SimpleDialog(
        title: const Text('Generate rapor untuk kelas'),
        children: [
          for (final item in _classes)
            SimpleDialogOption(
              onPressed: () => Navigator.pop(context, item),
              child: Text('${item.name} (${item.gradeLevel})'),
            ),
        ],
      ),
    );
    if (picked == null) return;
    try {
      final result = await ref
          .read(eReportRepositoryProvider)
          .generateCards(
            widget.schoolId,
            periodId: widget.period.id,
            classId: picked.id,
          );
      if (!mounted) return;
      notify(
        context,
        'Rapor dibuat: ${result.created} baru, ${result.skipped} sudah ada.',
      );
      await _load();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: Text('Rapor · ${widget.period.name}'),
      actions: [
        IconButton(
          tooltip: 'Generate rapor',
          onPressed: _generate,
          icon: const Icon(Icons.playlist_add),
        ),
      ],
    ),
    body: RefreshIndicator(
      onRefresh: _load,
      child: AsyncBody<List<ReportCard>>(
        state: _state,
        retry: _load,
        emptyLabel:
            'Belum ada rapor pada periode ini. Gunakan tombol Generate.',
        builder: (items) => ListView.builder(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(12),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final card = items[index];
            return Card(
              margin: const EdgeInsets.only(bottom: 8),
              child: ListTile(
                title: Text(card.studentName),
                subtitle: Text(
                  '${card.className}${card.nisn == null ? '' : ' · NISN ${card.nisn}'}\n${card.statusLabel}',
                ),
                isThreeLine: true,
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute<void>(
                    builder: (_) => ReportCardDetailScreen(
                      schoolId: widget.schoolId,
                      card: card,
                      onChanged: _load,
                    ),
                  ),
                ),
              ),
            );
          },
        ),
      ),
    ),
  );
}

/// Detail kartu rapor: nilai per mapel, approval guru/kepsek, terbitkan PDF.
class ReportCardDetailScreen extends ConsumerStatefulWidget {
  const ReportCardDetailScreen({
    super.key,
    required this.schoolId,
    required this.card,
    required this.onChanged,
  });

  final String schoolId;
  final ReportCard card;
  final Future<void> Function() onChanged;

  @override
  ConsumerState<ReportCardDetailScreen> createState() =>
      _ReportCardDetailScreenState();
}

class _ReportCardDetailScreenState
    extends ConsumerState<ReportCardDetailScreen> {
  LoadState<List<ReportGrade>> _grades = const LoadState(loading: true);
  LoadState<List<ReportApproval>> _approvals = const LoadState(loading: true);

  EReportRepository get _repo => ref.read(eReportRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _grades = LoadState(data: _grades.data, loading: true);
      _approvals = LoadState(data: _approvals.data, loading: true);
    });
    try {
      final grades = await _repo.grades(widget.schoolId, widget.card.id);
      if (mounted) setState(() => _grades = LoadState.value(grades));
    } on Object catch (error) {
      if (mounted) {
        setState(() => _grades = LoadState.failure(apiMessage(error)));
      }
    }
    try {
      final approvals = await _repo.approvals(widget.schoolId, widget.card.id);
      if (mounted) setState(() => _approvals = LoadState.value(approvals));
    } on Object catch (error) {
      if (mounted) {
        setState(() => _approvals = LoadState.failure(apiMessage(error)));
      }
    }
  }

  Future<void> _editGrade(EditableSubject subject) async {
    final existing = (_grades.data ?? const <ReportGrade>[])
        .where((g) => g.subjectId == subject.id)
        .firstOrNull;
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => _GradeForm(
        title: 'Nilai · ${subject.name}',
        initialScore: existing?.score?.toString() ?? '',
        initialPredicate: existing?.predicate ?? '',
        initialDescription: existing?.description ?? '',
        onSubmit: (scoreText, predicate, description) async {
          double? parsed;
          if (scoreText.trim().isNotEmpty) {
            parsed = double.tryParse(scoreText.trim().replaceAll(',', '.'));
            if (parsed == null || parsed < 0 || parsed > 100) {
              return 'Nilai harus angka 0-100.';
            }
          }
          try {
            await _repo.upsertGrade(
              widget.schoolId,
              widget.card.id,
              subjectId: subject.id,
              score: parsed,
              predicate: predicate,
              description: description,
            );
            return null;
          } on Object catch (error) {
            return apiMessage(error);
          }
        },
      ),
    );
    if (saved == true) await _refreshAll();
  }

  Future<void> _refreshAll() async {
    await _load();
    await widget.onChanged();
  }

  Future<void> _approve({required String role, required String status}) async {
    String? comment;
    if (status == 'rejected') {
      comment = await showDialog<String>(
        context: context,
        builder: (context) => const _RejectCommentDialog(),
      );
      if (comment == null) return;
    }
    try {
      await _repo.approve(
        widget.schoolId,
        widget.card.id,
        role: role,
        status: status,
        comment: comment ?? '',
      );
      if (mounted) {
        notify(
          context,
          status == 'approved' ? 'Rapor disetujui.' : 'Rapor ditolak.',
        );
      }
      await _refreshAll();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  Future<void> _issueDocument() async {
    if (!await confirmDialog(
      context,
      'Terbitkan dokumen rapor ${widget.card.studentName}? '
      'Tindakan ini final dan membuat tautan verifikasi.',
    )) {
      return;
    }
    try {
      final me =
          (await ref.read(apiClientProvider).get('/auth/me'))['user']
              as Map<String, dynamic>;
      final doc = await _repo.issueDocument(
        widget.schoolId,
        widget.card.id,
        documentNumber: 'RAPOR-${widget.card.id.substring(0, 8).toUpperCase()}',
        title: 'Raport ${widget.card.studentName}',
        schoolLevel: me['school_level']?.toString() ?? '',
        payload: const {
          'student_name': '',
          'nisn': '',
          'class_name': '',
          'grades': [],
          'attendance': '',
          'notes': '',
        },
      );
      if (mounted) {
        notify(context, 'Dokumen terbit: ${doc.documentNumber}');
      }
      await _refreshAll();
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) {
    final card = widget.card;
    return Scaffold(
      appBar: AppBar(title: Text(card.studentName)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Card(
            child: ListTile(
              title: Text('${card.className} · ${card.periodName}'),
              subtitle: Text('Status rapor: ${card.statusLabel}'),
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Nilai mata pelajaran',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          AsyncBody<List<ReportGrade>>(
            state: _grades,
            retry: _load,
            emptyLabel: 'Belum ada nilai.',
            builder: (grades) => Column(
              children: [
                for (final grade in grades)
                  Card(
                    child: ListTile(
                      title: Text(grade.subjectName),
                      subtitle: Text(
                        'Nilai: ${grade.score?.toString() ?? '-'}'
                        '${grade.predicate.isEmpty ? '' : ' (${grade.predicate})'}'
                        '${grade.description.isEmpty ? '' : '\n${grade.description}'}',
                      ),
                    ),
                  ),
              ],
            ),
          ),
          if (card.editableSubjects.isNotEmpty) ...[
            const SizedBox(height: 8),
            for (final subject in card.editableSubjects)
              OutlinedButton.icon(
                onPressed: () => _editGrade(subject),
                icon: const Icon(Icons.edit_outlined),
                label: Text('Isi nilai ${subject.name}'),
              ),
          ],
          const SizedBox(height: 16),
          Text('Persetujuan', style: Theme.of(context).textTheme.titleMedium),
          AsyncBody<List<ReportApproval>>(
            state: _approvals,
            retry: _load,
            emptyLabel: 'Belum ada persetujuan.',
            builder: (items) => Column(
              children: [
                for (final item in items)
                  Card(
                    child: ListTile(
                      title: Text(
                        '${item.role == "teacher" ? "Guru" : "Kepsek"} · ${item.status}',
                      ),
                      subtitle: item.comment.isEmpty
                          ? null
                          : Text(item.comment),
                    ),
                  ),
              ],
            ),
          ),
          if (card.canApproveTeacher)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Wrap(
                spacing: 8,
                children: [
                  FilledButton(
                    onPressed: () =>
                        _approve(role: 'teacher', status: 'approved'),
                    child: const Text('Setujui (guru)'),
                  ),
                  OutlinedButton(
                    onPressed: () =>
                        _approve(role: 'teacher', status: 'rejected'),
                    child: const Text('Tolak'),
                  ),
                ],
              ),
            ),
          if (card.canApprovePrincipal)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Wrap(
                spacing: 8,
                children: [
                  FilledButton(
                    onPressed: () =>
                        _approve(role: 'principal', status: 'approved'),
                    child: const Text('Sahkan (kepsek)'),
                  ),
                  OutlinedButton(
                    onPressed: () =>
                        _approve(role: 'principal', status: 'rejected'),
                    child: const Text('Tolak'),
                  ),
                ],
              ),
            ),
          if (card.canIssueDocument)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: FilledButton.icon(
                onPressed: _issueDocument,
                icon: const Icon(Icons.verified_outlined),
                label: const Text('Terbitkan dokumen rapor'),
              ),
            ),
        ],
      ),
    );
  }
}

class _RejectCommentDialog extends StatefulWidget {
  const _RejectCommentDialog();

  @override
  State<_RejectCommentDialog> createState() => _RejectCommentDialogState();
}

class _RejectCommentDialogState extends State<_RejectCommentDialog> {
  final _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Alasan penolakan'),
    content: TextField(
      controller: _controller,
      maxLines: 3,
      decoration: const InputDecoration(labelText: 'Catatan'),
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

class _GradeForm extends StatefulWidget {
  const _GradeForm({
    required this.title,
    required this.initialScore,
    required this.initialPredicate,
    required this.initialDescription,
    required this.onSubmit,
  });

  final String title;
  final String initialScore;
  final String initialPredicate;
  final String initialDescription;
  final Future<String?> Function(
    String score,
    String predicate,
    String description,
  )
  onSubmit;

  @override
  State<_GradeForm> createState() => _GradeFormState();
}

class _GradeFormState extends State<_GradeForm> {
  late final TextEditingController _score = TextEditingController(
    text: widget.initialScore,
  );
  late final TextEditingController _predicate = TextEditingController(
    text: widget.initialPredicate,
  );
  late final TextEditingController _description = TextEditingController(
    text: widget.initialDescription,
  );
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    _score.dispose();
    _predicate.dispose();
    _description.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final error = await widget.onSubmit(
      _score.text,
      _predicate.text.trim(),
      _description.text.trim(),
    );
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
    title: widget.title,
    error: _error,
    saving: _saving,
    onSubmit: _submit,
    children: [
      FormFieldInput(
        label: 'Nilai (0-100, kosongkan untuk hapus)',
        controller: _score,
        keyboard: const TextInputType.numberWithOptions(decimal: true),
      ),
      FormFieldInput(label: 'Predikat (opsional)', controller: _predicate),
      FormFieldInput(
        label: 'Deskripsi (opsional)',
        controller: _description,
        maxLines: 3,
      ),
    ],
  );
}
