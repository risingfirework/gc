import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import '../common/image_picker_helper.dart';
import 'teacher_repository.dart';

/// State loader seragam: muat ulang, error dengan tombol coba lagi.
class _LoadState<T> {
  const _LoadState({this.data, this.error, this.loading = false});
  final T? data;
  final String? error;
  final bool loading;

  _LoadState.busy() : this(loading: true);
  _LoadState.value(T value) : this(data: value);
  _LoadState.failure(String message) : this(error: message);
}

class _AsyncBody<T> extends StatelessWidget {
  const _AsyncBody({
    required this.state,
    required this.retry,
    required this.builder,
    this.emptyLabel = 'Belum ada data.',
  });

  final _LoadState<T> state;
  final VoidCallback retry;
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
            Text(
              state.error!,
              textAlign: TextAlign.center,
              style: const TextStyle(color: Colors.redAccent),
            ),
            TextButton(onPressed: retry, child: const Text('Coba lagi')),
          ],
        ),
      );
    }
    final data = state.data;
    if (data == null) return const SizedBox.shrink();
    final isEmpty = data is List && data.isEmpty;
    if (isEmpty) return Center(child: Text(emptyLabel));
    return builder(data);
  }
}

void _notify(BuildContext context, String message) =>
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(message)));

Future<bool> _confirm(BuildContext context, String message) async =>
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

class _Field extends StatelessWidget {
  const _Field({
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

// ---------------------------------------------------------------------------
// Halaman paket
// ---------------------------------------------------------------------------

class TeacherPackagesScreen extends ConsumerStatefulWidget {
  const TeacherPackagesScreen({super.key});

  @override
  ConsumerState<TeacherPackagesScreen> createState() =>
      _TeacherPackagesScreenState();
}

class _TeacherPackagesScreenState extends ConsumerState<TeacherPackagesScreen> {
  _LoadState<List<TeacherPackage>> _state = const _LoadState(loading: true);
  TeacherMasters _masters = TeacherMasters.empty;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = _LoadState<List<TeacherPackage>>.busy());
    final repository = ref.read(teacherRepositoryProvider);
    try {
      final results = await Future.wait([
        repository.packages(),
        repository.masters(),
      ]);
      if (!mounted) return;
      setState(() {
        _masters = results[1] as TeacherMasters;
        _state = _LoadState<List<TeacherPackage>>.value(
          results[0] as List<TeacherPackage>,
        );
      });
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(
        () => _state = _LoadState<List<TeacherPackage>>.failure(error.message),
      );
    }
  }

  Future<void> _openForm({TeacherPackage? existing}) async {
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (context) => Padding(
        padding: EdgeInsets.only(
          bottom: MediaQuery.of(context).viewInsets.bottom,
        ),
        child: _PackageForm(masters: _masters, existing: existing),
      ),
    );
    if (saved == true) await _reload();
  }

  Future<void> _delete(TeacherPackage package) async {
    if (!await _confirm(context, 'Hapus paket "${package.title}"?')) return;
    try {
      await ref.read(teacherRepositoryProvider).deletePackage(package.id);
      if (!mounted) return;
      _notify(context, 'Paket dihapus.');
      await _reload();
    } on ApiFailure catch (error) {
      if (mounted) _notify(context, error.message);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Paket saya')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: () => _openForm(),
      icon: const Icon(Icons.add),
      label: const Text('Paket baru'),
    ),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncBody<List<TeacherPackage>>(
        state: _state,
        retry: _reload,
        emptyLabel: 'Belum ada paket. Buat paket pertama Anda.',
        builder: (items) => ListView.separated(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
          itemCount: items.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(item.title),
                subtitle: Text(
                  '${item.jenjang} · ${item.isCBT ? "CBT" : "Rp ${item.price.toStringAsFixed(0)}"} · ${item.isActive ? "Aktif" : "Nonaktif"} · '
                  '${item.salesCount} terjual',
                ),
                trailing: PopupMenuButton<String>(
                  onSelected: (value) => value == 'edit'
                      ? _openForm(existing: item)
                      : _delete(item),
                  itemBuilder: (context) => const [
                    PopupMenuItem(value: 'edit', child: Text('Ubah')),
                    PopupMenuItem(value: 'delete', child: Text('Hapus')),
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

class _PackageForm extends ConsumerStatefulWidget {
  const _PackageForm({required this.masters, this.existing});
  final TeacherMasters masters;
  final TeacherPackage? existing;

  @override
  ConsumerState<_PackageForm> createState() => _PackageFormState();
}

class _PackageFormState extends ConsumerState<_PackageForm> {
  late final TextEditingController _title = TextEditingController(
    text: widget.existing?.title ?? '',
  );
  late final TextEditingController _kode = TextEditingController(
    text: widget.existing?.kode ?? '',
  );
  late final TextEditingController _description = TextEditingController(
    text: widget.existing?.description ?? '',
  );
  late final TextEditingController _price = TextEditingController(
    text: widget.existing == null
        ? '25000'
        : widget.existing!.price.toStringAsFixed(0),
  );
  late final TextEditingController _validity = TextEditingController(
    text: widget.existing == null ? '30' : '${widget.existing!.validityDays}',
  );

  late String _jenjang =
      widget.existing?.jenjang ??
      (widget.masters.levels.isEmpty ? 'SMA' : widget.masters.levels.first);
  late String _examType = widget.existing?.examType ?? 'sell';
  late bool _active = widget.existing?.isActive ?? false;
  String? _kategoriId;
  String? _kelasId;
  String? _error;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    _kategoriId = widget.masters.kategoris.isNotEmpty
        ? widget.masters.kategoris.first.id
        : null;
    _kelasId = widget.masters.kelas.isNotEmpty
        ? widget.masters.kelas.first.id
        : null;
  }

  @override
  void dispose() {
    _title.dispose();
    _kode.dispose();
    _description.dispose();
    _price.dispose();
    _validity.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final title = _title.text.trim();
    if (title.isEmpty) {
      setState(() => _error = 'Judul paket wajib diisi.');
      return;
    }
    final isSell = _examType == 'sell';
    final price = isSell ? (double.tryParse(_price.text.trim()) ?? -1) : 0.0;
    if (isSell && price < 0) {
      setState(() => _error = 'Harga harus angka dan tidak negatif.');
      return;
    }
    if (isSell && _kode.text.trim().isEmpty) {
      setState(() => _error = 'Kode paket wajib diisi untuk paket belajar.');
      return;
    }
    final validity = int.tryParse(_validity.text.trim()) ?? 0;
    if (validity < 1) {
      setState(() => _error = 'Masa berlaku minimal 1 hari.');
      return;
    }
    if (_kategoriId == null || _kelasId == null) {
      setState(
        () => _error =
            'Master kategori dan kelas belum tersedia. '
            'Hubungi admin platform untuk mengisinya.',
      );
      return;
    }
    setState(() {
      _error = null;
      _saving = true;
    });
    try {
      await ref
          .read(teacherRepositoryProvider)
          .savePackage(
            id: widget.existing?.id,
            body: {
              'title': title,
              'kode': isSell ? _kode.text.trim().toUpperCase() : '',
              'description': _description.text.trim(),
              'price': price,
              'validity_days': validity,
              'status': _active ? 'active' : 'inactive',
              'jenjang': _jenjang,
              'exam_type': _examType,
              'kategori_id': _kategoriId,
              'kelas_id': _kelasId,
            },
          );
      if (!mounted) return;
      Navigator.pop(context, true);
      _notify(
        context,
        widget.existing == null
            ? 'Paket dibuat. Status nonaktif sampai Anda aktifkan.'
            : 'Paket diperbarui.',
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) => SafeArea(
    child: SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.existing == null ? 'Paket baru' : 'Ubah paket',
            style: Theme.of(context).textTheme.titleLarge,
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                _error!,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
          _Field(label: 'Judul paket', controller: _title),
          _Field(label: 'Deskripsi', controller: _description, maxLines: 3),
          DropdownButtonFormField<String>(
            initialValue: _jenjang,
            decoration: const InputDecoration(labelText: 'Jenjang'),
            items: [
              for (final level in widget.masters.levels)
                DropdownMenuItem(value: level, child: Text(level)),
            ],
            onChanged: (value) => setState(() => _jenjang = value ?? _jenjang),
          ),
          DropdownButtonFormField<String>(
            initialValue: _examType,
            decoration: const InputDecoration(labelText: 'Jenis paket'),
            items: const [
              DropdownMenuItem(
                value: 'sell',
                child: Text('Paket belajar (dijual)'),
              ),
              DropdownMenuItem(value: 'cbt', child: Text('Ujian CBT sekolah')),
            ],
            onChanged: (value) =>
                setState(() => _examType = value ?? _examType),
          ),
          if (_examType == 'sell') ...[
            _Field(label: 'Kode paket', controller: _kode, hint: 'MAT-SMA-01'),
            _Field(
              label: 'Harga (Rp)',
              controller: _price,
              keyboard: TextInputType.number,
            ),
          ],
          _Field(
            label: 'Masa berlaku (hari)',
            controller: _validity,
            keyboard: TextInputType.number,
          ),
          DropdownButtonFormField<String>(
            initialValue: _kategoriId,
            decoration: const InputDecoration(labelText: 'Kategori'),
            items: [
              for (final item in widget.masters.kategoris)
                DropdownMenuItem(value: item.id, child: Text(item.name)),
            ],
            onChanged: (value) => setState(() => _kategoriId = value),
          ),
          DropdownButtonFormField<String>(
            initialValue: _kelasId,
            decoration: const InputDecoration(labelText: 'Kelas'),
            items: [
              for (final item in widget.masters.kelas)
                DropdownMenuItem(value: item.id, child: Text(item.name)),
            ],
            onChanged: (value) => setState(() => _kelasId = value),
          ),
          SwitchListTile(
            value: _active,
            onChanged: (value) => setState(() => _active = value),
            title: const Text('Aktifkan paket'),
            contentPadding: EdgeInsets.zero,
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _saving ? null : _submit,
            child: Text(_saving ? 'Menyimpan...' : 'Simpan paket'),
          ),
        ],
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Halaman ujian
// ---------------------------------------------------------------------------

class TeacherExamsScreen extends ConsumerStatefulWidget {
  const TeacherExamsScreen({super.key});

  @override
  ConsumerState<TeacherExamsScreen> createState() => _TeacherExamsScreenState();
}

class _TeacherExamsScreenState extends ConsumerState<TeacherExamsScreen> {
  _LoadState<List<TeacherExam>> _state = const _LoadState(loading: true);
  List<TeacherPackage> _packages = const [];

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = _LoadState<List<TeacherExam>>.busy());
    final repository = ref.read(teacherRepositoryProvider);
    try {
      final results = await Future.wait([
        repository.exams(),
        repository.packages(),
      ]);
      if (!mounted) return;
      _packages = results[1] as List<TeacherPackage>;
      setState(
        () => _state = _LoadState<List<TeacherExam>>.value(
          results[0] as List<TeacherExam>,
        ),
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(
        () => _state = _LoadState<List<TeacherExam>>.failure(error.message),
      );
    }
  }

  Future<void> _openForm({TeacherExam? existing}) async {
    if (_packages.isEmpty) {
      _notify(context, 'Buat paket terlebih dahulu.');
      return;
    }
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (context) => Padding(
        padding: EdgeInsets.only(
          bottom: MediaQuery.of(context).viewInsets.bottom,
        ),
        child: _ExamForm(packages: _packages, existing: existing),
      ),
    );
    if (saved == true) await _reload();
  }

  Future<void> _delete(TeacherExam exam) async {
    if (!await _confirm(context, 'Hapus ujian "${exam.title}"?')) return;
    try {
      await ref.read(teacherRepositoryProvider).deleteExam(exam.id);
      if (!mounted) return;
      _notify(context, 'Ujian dihapus.');
      await _reload();
    } on ApiFailure catch (error) {
      if (mounted) _notify(context, error.message);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Ujian saya')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: () => _openForm(),
      icon: const Icon(Icons.add),
      label: const Text('Ujian baru'),
    ),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncBody<List<TeacherExam>>(
        state: _state,
        retry: _reload,
        emptyLabel: 'Belum ada ujian.',
        builder: (items) => ListView.separated(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
          itemCount: items.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(item.title),
                subtitle: Text(
                  '${item.packageTitle} · ${item.durationMinutes} menit · '
                  '${item.totalQuestions} soal · ${item.status == 'active' ? 'Aktif' : 'Nonaktif'}',
                ),
                trailing: PopupMenuButton<String>(
                  onSelected: (value) => value == 'edit'
                      ? _openForm(existing: item)
                      : _delete(item),
                  itemBuilder: (context) => const [
                    PopupMenuItem(value: 'edit', child: Text('Ubah')),
                    PopupMenuItem(value: 'delete', child: Text('Hapus')),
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

class _ExamForm extends ConsumerStatefulWidget {
  const _ExamForm({required this.packages, this.existing});
  final List<TeacherPackage> packages;
  final TeacherExam? existing;

  @override
  ConsumerState<_ExamForm> createState() => _ExamFormState();
}

class _ExamFormState extends ConsumerState<_ExamForm> {
  late final TextEditingController _title = TextEditingController(
    text: widget.existing?.title ?? '',
  );
  late final TextEditingController _duration = TextEditingController(
    text: widget.existing == null
        ? '60'
        : '${widget.existing!.durationMinutes}',
  );
  late final TextEditingController _total = TextEditingController(
    text: widget.existing == null ? '20' : '${widget.existing!.totalQuestions}',
  );
  late final TextEditingController _passing = TextEditingController(
    text: widget.existing == null
        ? '75'
        : widget.existing!.passingScore.toStringAsFixed(0),
  );

  late String _packageId =
      widget.existing?.packageId ?? widget.packages.first.id;
  late bool _active = widget.existing?.status != 'inactive';
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    _title.dispose();
    _duration.dispose();
    _total.dispose();
    _passing.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final title = _title.text.trim();
    if (title.isEmpty) {
      setState(() => _error = 'Judul ujian wajib diisi.');
      return;
    }
    final duration = int.tryParse(_duration.text.trim()) ?? 0;
    final total = int.tryParse(_total.text.trim()) ?? 0;
    final passing = double.tryParse(_passing.text.trim()) ?? -1;
    if (duration < 1 || total < 1) {
      setState(() => _error = 'Durasi dan jumlah soal minimal 1.');
      return;
    }
    if (passing < 0 || passing > 100) {
      setState(() => _error = 'Ambang lulus berada di rentang 0-100.');
      return;
    }
    setState(() {
      _error = null;
      _saving = true;
    });
    try {
      await ref
          .read(teacherRepositoryProvider)
          .saveExam(
            id: widget.existing?.id,
            body: {
              'package_id': _packageId,
              'title': title,
              'duration_minutes': duration,
              'total_questions': total,
              'passing_score': passing,
              'passing_mode': 'manual',
              'status': _active ? 'active' : 'inactive',
            },
          );
      if (!mounted) return;
      Navigator.pop(context, true);
      _notify(
        context,
        widget.existing == null ? 'Ujian dibuat.' : 'Ujian diperbarui.',
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) => SafeArea(
    child: SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.existing == null ? 'Ujian baru' : 'Ubah ujian',
            style: Theme.of(context).textTheme.titleLarge,
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                _error!,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
          DropdownButtonFormField<String>(
            initialValue: _packageId,
            decoration: const InputDecoration(labelText: 'Paket'),
            items: [
              for (final item in widget.packages)
                DropdownMenuItem(value: item.id, child: Text(item.title)),
            ],
            onChanged: (value) =>
                setState(() => _packageId = value ?? _packageId),
          ),
          _Field(label: 'Judul ujian', controller: _title),
          _Field(
            label: 'Durasi (menit)',
            controller: _duration,
            keyboard: TextInputType.number,
          ),
          _Field(
            label: 'Jumlah soal',
            controller: _total,
            keyboard: TextInputType.number,
          ),
          _Field(
            label: 'Ambang lulus (0-100)',
            controller: _passing,
            keyboard: TextInputType.number,
          ),
          SwitchListTile(
            value: _active,
            onChanged: (value) => setState(() => _active = value),
            title: const Text('Aktifkan ujian'),
            contentPadding: EdgeInsets.zero,
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _saving ? null : _submit,
            child: Text(_saving ? 'Menyimpan...' : 'Simpan ujian'),
          ),
        ],
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Halaman bank soal
// ---------------------------------------------------------------------------

class TeacherQuestionsScreen extends ConsumerStatefulWidget {
  const TeacherQuestionsScreen({super.key});

  @override
  ConsumerState<TeacherQuestionsScreen> createState() =>
      _TeacherQuestionsScreenState();
}

class _TeacherQuestionsScreenState
    extends ConsumerState<TeacherQuestionsScreen> {
  _LoadState<List<TeacherQuestion>> _state = const _LoadState(loading: true);
  List<TeacherExam> _exams = const [];

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = _LoadState<List<TeacherQuestion>>.busy());
    final repository = ref.read(teacherRepositoryProvider);
    try {
      final results = await Future.wait([
        repository.questions(),
        repository.exams(),
      ]);
      if (!mounted) return;
      _exams = results[1] as List<TeacherExam>;
      setState(
        () => _state = _LoadState<List<TeacherQuestion>>.value(
          results[0] as List<TeacherQuestion>,
        ),
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(
        () => _state = _LoadState<List<TeacherQuestion>>.failure(error.message),
      );
    }
  }

  Future<void> _openForm({TeacherQuestion? existing}) async {
    if (_exams.isEmpty) {
      _notify(context, 'Buat ujian terlebih dahulu.');
      return;
    }
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (context) => SizedBox(
        height: MediaQuery.sizeOf(context).height * 0.9,
        child: _QuestionForm(exams: _exams, existing: existing),
      ),
    );
    if (saved == true) await _reload();
  }

  Future<void> _delete(TeacherQuestion question) async {
    if (!await _confirm(context, 'Hapus soal ini?')) return;
    try {
      await ref.read(teacherRepositoryProvider).deleteQuestion(question.id);
      if (!mounted) return;
      _notify(context, 'Soal dihapus.');
      await _reload();
    } on ApiFailure catch (error) {
      if (mounted) _notify(context, error.message);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Bank soal')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: () => _openForm(),
      icon: const Icon(Icons.add),
      label: const Text('Soal baru'),
    ),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncBody<List<TeacherQuestion>>(
        state: _state,
        retry: _reload,
        emptyLabel: 'Belum ada soal.',
        builder: (items) => ListView.separated(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 88),
          itemCount: items.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final item = items[index];
            final preview = item.options.isEmpty
                ? 'Essay'
                : '${item.options.length} pilihan · jawaban ${item.correctAnswer}';
            return Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(
                  item.contentText,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                subtitle: Text('${item.examTitle} · $preview'),
                trailing: PopupMenuButton<String>(
                  onSelected: (value) => value == 'edit'
                      ? _openForm(existing: item)
                      : _delete(item),
                  itemBuilder: (context) => const [
                    PopupMenuItem(value: 'edit', child: Text('Ubah')),
                    PopupMenuItem(value: 'delete', child: Text('Hapus')),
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

class _QuestionForm extends ConsumerStatefulWidget {
  const _QuestionForm({required this.exams, this.existing});
  final List<TeacherExam> exams;
  final TeacherQuestion? existing;

  @override
  ConsumerState<_QuestionForm> createState() => _QuestionFormState();
}

class _QuestionFormState extends ConsumerState<_QuestionForm> {
  late final TextEditingController _content = TextEditingController(
    text: widget.existing?.contentText ?? '',
  );
  late final TextEditingController _subject = TextEditingController(
    text: widget.existing?.subjectName ?? '',
  );
  late final TextEditingController _explanation = TextEditingController(
    text: widget.existing?.explanationText ?? '',
  );
  late final List<TextEditingController> _options = () {
    final source = widget.existing?.options ?? const [];
    return List.generate(
      4,
      (index) => TextEditingController(
        text: index < source.length ? source[index].content : '',
      ),
    );
  }();
  late final List<String> _keys = const ['A', 'B', 'C', 'D'];

  late String _examId = widget.existing?.examId ?? widget.exams.first.id;
  late String _correct = widget.existing?.correctAnswer ?? 'A';

  @override
  void initState() {
    super.initState();
    _imageUrl = widget.existing?.imageUrl ?? '';
  }

  String _imageUrl = '';
  bool _uploading = false;
  String? _error;
  bool _saving = false;

  @override
  void dispose() {
    _content.dispose();
    _subject.dispose();
    _explanation.dispose();
    for (final controller in _options) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _pickImage() async {
    final file = await pickImageFromGallery();
    if (file == null) return;
    setState(() {
      _uploading = true;
      _error = null;
    });
    try {
      final url = await ref.read(apiClientProvider).uploadMedia(file.path);
      if (mounted) {
        setState(() {
          _uploading = false;
          _imageUrl = url;
        });
      }
    } on Object catch (error) {
      if (mounted) {
        setState(() {
          _uploading = false;
          _error = apiMessage(error);
        });
      }
    }
  }

  Future<void> _submit() async {
    final content = _content.text.trim();
    if (content.isEmpty) {
      setState(() => _error = 'Teks soal wajib diisi.');
      return;
    }
    final filled = <TeacherQuestionOption>[
      for (var index = 0; index < _options.length; index++)
        if (_options[index].text.trim().isNotEmpty)
          TeacherQuestionOption(
            key: _keys[index],
            content: _options[index].text.trim(),
          ),
    ];
    if (filled.length < 2) {
      setState(() => _error = 'Isi minimal 2 opsi jawaban.');
      return;
    }
    if (!filled.any((option) => option.key == _correct)) {
      setState(
        () => _error = 'Kunci jawaban harus salah satu opsi yang diisi.',
      );
      return;
    }
    setState(() {
      _error = null;
      _saving = true;
    });
    try {
      await ref
          .read(teacherRepositoryProvider)
          .saveQuestion(
            id: widget.existing?.id,
            body: {
              'exam_id': _examId,
              'subject_name': _subject.text.trim().isEmpty
                  ? 'Umum'
                  : _subject.text.trim(),
              'chapter_name': '',
              'content_text': content,
              'options': [for (final option in filled) option.toJson()],
              'correct_answer': _correct,
              'score_weight': 1,
              'explanation_text': _explanation.text.trim(),
              'question_image_url': _imageUrl,
              'status': 'active',
              'question_type': 'single_choice',
            },
          );
      if (!mounted) return;
      Navigator.pop(context, true);
      _notify(
        context,
        widget.existing == null ? 'Soal ditambahkan.' : 'Soal diperbarui.',
      );
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) => SafeArea(
    child: SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.existing == null ? 'Soal baru' : 'Ubah soal',
            style: Theme.of(context).textTheme.titleLarge,
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                _error!,
                style: const TextStyle(color: Colors.redAccent),
              ),
            ),
          DropdownButtonFormField<String>(
            initialValue: _examId,
            decoration: const InputDecoration(labelText: 'Ujian'),
            items: [
              for (final item in widget.exams)
                DropdownMenuItem(
                  value: item.id,
                  child: Text(
                    '${item.packageTitle} · ${item.title}',
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
            ],
            onChanged: (value) => setState(() => _examId = value ?? _examId),
          ),
          _Field(label: 'Mapel / bab (opsional)', controller: _subject),
          _Field(label: 'Teks soal', controller: _content, maxLines: 4),
          const SizedBox(height: 4),
          if (_imageUrl.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Row(
                children: [
                  Expanded(
                    child: Image.network(
                      _imageUrl,
                      height: 120,
                      fit: BoxFit.contain,
                      errorBuilder: (_, __, ___) =>
                          const Text('Pratinjau gambar tidak dimuat.'),
                    ),
                  ),
                  IconButton(
                    tooltip: 'Hapus gambar',
                    onPressed: _uploading
                        ? null
                        : () => setState(() => _imageUrl = ''),
                    icon: const Icon(Icons.close),
                  ),
                ],
              ),
            ),
          OutlinedButton.icon(
            onPressed: _uploading ? null : _pickImage,
            icon: const Icon(Icons.add_photo_alternate_outlined),
            label: Text(
              _uploading ? 'Mengunggah...' : 'Gambar soal (opsional)',
            ),
          ),
          const SizedBox(height: 8),
          const Text('Opsi jawaban (pilih kunci)'),
          RadioGroup<String>(
            groupValue: _correct,
            onChanged: (value) => setState(() => _correct = value ?? _correct),
            child: Column(
              children: [
                for (var index = 0; index < _options.length; index++)
                  Row(
                    children: [
                      Radio<String>(value: _keys[index]),
                      Expanded(
                        child: TextField(
                          controller: _options[index],
                          decoration: InputDecoration(
                            labelText: 'Opsi ${_keys[index]}',
                          ),
                        ),
                      ),
                    ],
                  ),
              ],
            ),
          ),
          _Field(
            label: 'Pembahasan (opsional)',
            controller: _explanation,
            maxLines: 3,
          ),
          const SizedBox(height: 12),
          FilledButton(
            onPressed: _saving ? null : _submit,
            child: Text(_saving ? 'Menyimpan...' : 'Simpan soal'),
          ),
        ],
      ),
    ),
  );
}

// ---------------------------------------------------------------------------
// Pemantauan CBT
// ---------------------------------------------------------------------------

class TeacherCBTMonitorScreen extends ConsumerStatefulWidget {
  const TeacherCBTMonitorScreen({super.key});

  @override
  ConsumerState<TeacherCBTMonitorScreen> createState() =>
      _TeacherCBTMonitorScreenState();
}

class _TeacherCBTMonitorScreenState
    extends ConsumerState<TeacherCBTMonitorScreen> {
  _LoadState<List<CBTPublication>> _state = const _LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = _LoadState<List<CBTPublication>>.busy());
    try {
      final items = await ref.read(teacherRepositoryProvider).cbtSettings();
      if (!mounted) return;
      setState(() => _state = _LoadState<List<CBTPublication>>.value(items));
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(
        () => _state = _LoadState<List<CBTPublication>>.failure(error.message),
      );
    }
  }

  Future<void> _togglePublish(CBTPublication item) async {
    try {
      await ref
          .read(teacherRepositoryProvider)
          .setCBTPublish(item.examId, !item.publishPembahasan);
      if (!mounted) return;
      _notify(
        context,
        item.publishPembahasan
            ? 'Pembahasan disembunyikan.'
            : 'Pembahasan dipublikasikan.',
      );
      await _reload();
    } on ApiFailure catch (error) {
      if (mounted) _notify(context, error.message);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Pemantauan CBT')),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncBody<List<CBTPublication>>(
        state: _state,
        retry: _reload,
        emptyLabel: 'Belum ada ujian CBT.',
        builder: (items) => ListView.separated(
          padding: const EdgeInsets.all(16),
          itemCount: items.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final item = items[index];
            return Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(item.examTitle),
                subtitle: Text(
                  '${item.packageTitle} · ${item.jenjang} · ${item.participated} peserta · '
                  'pembahasan ${item.publishPembahasan ? "terbit" : "belum"}',
                ),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute<void>(
                    builder: (_) => TeacherParticipantsScreen(
                      publication: item,
                      onPublishChanged: _reload,
                    ),
                  ),
                ),
                onLongPress: () => _togglePublish(item),
              ),
            );
          },
        ),
      ),
    ),
  );
}

class TeacherParticipantsScreen extends ConsumerStatefulWidget {
  const TeacherParticipantsScreen({
    super.key,
    required this.publication,
    required this.onPublishChanged,
  });

  final CBTPublication publication;
  final Future<void> Function() onPublishChanged;

  @override
  ConsumerState<TeacherParticipantsScreen> createState() =>
      _TeacherParticipantsScreenState();
}

class _TeacherParticipantsScreenState
    extends ConsumerState<TeacherParticipantsScreen> {
  _LoadState<List<CBTParticipantRow>> _state = const _LoadState(loading: true);

  @override
  void initState() {
    super.initState();
    _reload();
  }

  Future<void> _reload() async {
    setState(() => _state = _LoadState<List<CBTParticipantRow>>.busy());
    try {
      final items = await ref
          .read(teacherRepositoryProvider)
          .participants(widget.publication.examId);
      if (!mounted) return;
      setState(() => _state = _LoadState<List<CBTParticipantRow>>.value(items));
    } on ApiFailure catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _state = _LoadState<List<CBTParticipantRow>>.failure(error.message),
      );
    }
  }

  Future<void> _runAction(
    CBTParticipantRow row,
    String label,
    Future<void> Function() action,
  ) async {
    if (!await _confirm(context, '$label untuk ${row.name}?')) return;
    try {
      await action();
      if (!mounted) return;
      _notify(context, '$label berhasil.');
      await _reload();
    } on ApiFailure catch (error) {
      if (mounted) _notify(context, error.message);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text('Peserta · ${widget.publication.examTitle}')),
    body: RefreshIndicator(
      onRefresh: _reload,
      child: _AsyncBody<List<CBTParticipantRow>>(
        state: _state,
        retry: _reload,
        emptyLabel: 'Belum ada peserta.',
        builder: (items) => ListView.separated(
          padding: const EdgeInsets.all(16),
          itemCount: items.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final row = items[index];
            final status = row.submitted
                ? '${row.passed ? "Lulus" : "Belum lulus"} · ${row.totalScore.toStringAsFixed(1)}'
                : row.paused
                ? 'Dijeda'
                : 'Sedang mengerjakan';
            return Card(
              margin: EdgeInsets.zero,
              child: ListTile(
                title: Text(row.name.isEmpty ? row.email : row.name),
                subtitle: Text(
                  '${row.email}\n$status'
                  '${row.screenLocked ? " · terkunci layar" : ""}',
                ),
                isThreeLine: true,
                trailing: PopupMenuButton<String>(
                  onSelected: (value) => value == 'reset'
                      ? _runAction(
                          row,
                          'Reset perangkat',
                          () => ref
                              .read(teacherRepositoryProvider)
                              .resetParticipantDevice(
                                widget.publication.examId,
                                row.userExamId,
                              ),
                        )
                      : _runAction(
                          row,
                          'Lanjutkan',
                          () => ref
                              .read(teacherRepositoryProvider)
                              .resumeParticipant(
                                widget.publication.examId,
                                row.userExamId,
                              ),
                        ),
                  itemBuilder: (context) => const [
                    PopupMenuItem(value: 'resume', child: Text('Lanjutkan')),
                    PopupMenuItem(
                      value: 'reset',
                      child: Text('Reset perangkat'),
                    ),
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
