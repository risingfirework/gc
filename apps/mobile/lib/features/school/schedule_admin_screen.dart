import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/api_client.dart';
import '../common/async_ui.dart';
import '../teacher/journal_screens.dart' show ScheduleSlot, dayLabel, dayLabels;
import 'school_admin_repository.dart';

List<dynamic> _asList(dynamic value) => value is List ? value : const [];

/// Draf slot jadwal untuk disimpan (PUT mengirim semua slot sekaligus).
class ScheduleDraftSlot {
  const ScheduleDraftSlot({
    this.id = '',
    this.subjectId = '',
    this.teacherUserId = '',
    this.dayOfWeek = 1,
    this.periodStart = 1,
    this.periodCount = 2,
    this.room = '',
    this.note = '',
  });

  final String id;
  final String subjectId;
  final String teacherUserId;
  final int dayOfWeek;
  final int periodStart;
  final int periodCount;
  final String room;
  final String note;

  factory ScheduleDraftSlot.fromSlot(ScheduleSlot slot) => ScheduleDraftSlot(
    id: slot.id,
    subjectId: slot.subjectId,
    teacherUserId: slot.teacherUserId,
    dayOfWeek: slot.dayOfWeek,
    periodStart: slot.periodStart,
    periodCount: slot.periodCount,
    room: slot.room,
    note: slot.note,
  );

  Map<String, dynamic> toJson() => {
    'subject_id': subjectId,
    'teacher_user_id': teacherUserId,
    'day_of_week': dayOfWeek,
    'period_start': periodStart,
    'period_count': periodCount,
    'room': room,
    'note': note,
  };
}

class ScheduleAdminRepository {
  ScheduleAdminRepository(this._api);
  final ApiClient _api;

  Future<List<ScheduleSlot>> slots(String schoolId, String classId) async {
    final data = await _api.get(
      '/schools/$schoolId/schedule',
      query: {'class_id': classId},
    );
    return _asList(data['slots'])
        .whereType<Map<String, dynamic>>()
        .map(ScheduleSlot.fromJson)
        .toList(growable: false);
  }

  Future<void> saveSlots(
    String schoolId,
    String classId,
    List<ScheduleDraftSlot> slots,
  ) => _api.put('/schools/$schoolId/schedule', {
    'class_id': classId,
    'slots': [for (final slot in slots) slot.toJson()],
  });
}

final scheduleAdminRepositoryProvider = Provider<ScheduleAdminRepository>(
  (ref) => ScheduleAdminRepository(ref.watch(apiClientProvider)),
);

/// Editor jadwal KBM untuk operator: pilih kelas, atur slot, simpan semua.
class ScheduleAdminScreen extends ConsumerStatefulWidget {
  const ScheduleAdminScreen({super.key, required this.schoolId});

  final String schoolId;

  @override
  ConsumerState<ScheduleAdminScreen> createState() =>
      _ScheduleAdminScreenState();
}

class _ScheduleAdminScreenState extends ConsumerState<ScheduleAdminScreen> {
  LoadState<List<SchoolClass>> _classes = const LoadState(loading: true);
  LoadState<List<ScheduleSlot>> _slots = const LoadState();
  List<SchoolSubject> _subjects = const [];
  List<SchoolMember> _teachers = const [];
  String _classId = '';
  bool _dirty = false;
  bool _saving = false;

  ScheduleAdminRepository get _repo =>
      ref.read(scheduleAdminRepositoryProvider);
  SchoolAdminRepository get _admin => ref.read(schoolAdminRepositoryProvider);

  Map<String, String> get _subjectNames => {
    for (final item in _subjects) item.id: item.name,
  };
  Map<String, String> get _teacherNames => {
    for (final item in _teachers) item.userId: item.name,
  };

  @override
  void initState() {
    super.initState();
    _bootstrap();
  }

  Future<void> _bootstrap() async {
    setState(() {
      _classes = LoadState<List<SchoolClass>>.busy();
      _slots = LoadState<List<ScheduleSlot>>.busy();
    });
    try {
      final admin = _admin;
      final years = await admin.academicYears(widget.schoolId);
      final yearId =
          (years.where((item) => item.isCurrent).firstOrNull ??
                  years.firstOrNull)
              ?.id ??
          '';
      final classes = await admin.classes(
        widget.schoolId,
        academicYearId: yearId,
      );
      try {
        _subjects = (await admin.subjects(
          widget.schoolId,
        )).where((item) => item.isActive).toList(growable: false);
        _teachers = (await admin.members(widget.schoolId))
            .where((item) => item.role == 'teacher' && item.isActive)
            .toList(growable: false);
      } on Object {
        // Master data bersifat pendukung; editor tetap bisa dimuat.
      }
      if (!mounted) return;
      setState(() => _classes = LoadState<List<SchoolClass>>.value(classes));
      if (_classId.isEmpty) _classId = classes.firstOrNull?.id ?? '';
      await _loadSlots();
    } catch (error) {
      if (!mounted) return;
      setState(
        () =>
            _classes = LoadState<List<SchoolClass>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _loadSlots() async {
    if (_classId.isEmpty) {
      setState(() => _slots = LoadState.failure('Belum ada kelas.'));
      return;
    }
    setState(() => _slots = LoadState<List<ScheduleSlot>>.busy());
    try {
      final slots = await _repo.slots(widget.schoolId, _classId);
      if (!mounted) return;
      setState(() {
        _slots = LoadState<List<ScheduleSlot>>.value(slots);
        _dirty = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _slots = LoadState<List<ScheduleSlot>>.failure(apiMessage(error)),
      );
    }
  }

  Future<void> _selectClass(String value) async {
    if (_dirty &&
        !await confirmDialog(
          context,
          'Perubahan belum disimpan. Buang dan ganti kelas?',
        )) {
      return;
    }
    setState(() {
      _classId = value;
      _dirty = false;
    });
    await _loadSlots();
  }

  List<ScheduleDraftSlot> get _draft => [
    for (final slot in _slots.data ?? const <ScheduleSlot>[])
      ScheduleDraftSlot.fromSlot(slot),
  ];

  Future<void> _addSlot() async {
    if (_subjects.isEmpty || _teachers.isEmpty) {
      notify(context, 'Master mapel/guru belum tersedia.');
      return;
    }
    final saved = await openFormSheet(
      context,
      builder: (sheetContext) => _ScheduleSlotForm(
        subjects: [for (final item in _subjects) (item.id, item.name)],
        teachers: [for (final item in _teachers) (item.userId, item.name)],
        onSubmit: (draft) {
          final slots = [
            ..._slots.data ?? const <ScheduleSlot>[],
            _slotFromDraft(draft),
          ];
          setState(() {
            _slots = LoadState.value(slots);
            _dirty = true;
          });
        },
      ),
    );
    if (saved == true && mounted) {
      notify(
        context,
        'Slot ditambahkan. Tekan "Simpan semua" untuk menyimpan.',
      );
    }
  }

  Future<void> _removeSlot(ScheduleSlot slot) async {
    final slots = [..._slots.data ?? const <ScheduleSlot>[]]..remove(slot);
    setState(() {
      _slots = LoadState.value(slots);
      _dirty = true;
    });
  }

  ScheduleSlot _slotFromDraft(ScheduleDraftSlot slot) => ScheduleSlot(
    id: slot.id,
    classId: _classId,
    className: '',
    subjectId: slot.subjectId,
    subjectName: _subjectNames[slot.subjectId] ?? '',
    teacherUserId: slot.teacherUserId,
    teacherName: _teacherNames[slot.teacherUserId] ?? '',
    dayOfWeek: slot.dayOfWeek,
    periodStart: slot.periodStart,
    periodCount: slot.periodCount,
    room: slot.room,
    note: slot.note,
  );

  Future<void> _promptSave() async {
    if (!_dirty) {
      notify(context, 'Tidak ada perubahan untuk disimpan.');
      return;
    }
    try {
      await _save();
    } on Object {
      // _save sudah menampilkan pesan error.
    }
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    try {
      await _repo.saveSlots(widget.schoolId, _classId, _draft);
      if (!mounted) return;
      notify(context, 'Jadwal tersimpan.');
      await _loadSlots();
    } on ApiFailure catch (error) {
      if (!mounted) return;
      notify(
        context,
        error.statusCode == 409
            ? 'Bentrok: ${error.message}'
            : apiMessage(error),
      );
    } on Object catch (error) {
      if (mounted) notify(context, apiMessage(error));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Jadwal KBM')),
    floatingActionButton: FloatingActionButton.extended(
      onPressed: _slots.data == null ? null : _addSlot,
      icon: const Icon(Icons.add),
      label: const Text('Slot baru'),
    ),
    body: RefreshIndicator(
      onRefresh: _loadSlots,
      child: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
            child: Row(
              children: [
                Expanded(
                  child: _classes.data == null
                      ? const SizedBox(height: 56)
                      : DropdownButtonFormField<String>(
                          initialValue: _classId.isEmpty ? null : _classId,
                          isExpanded: true,
                          decoration: const InputDecoration(labelText: 'Kelas'),
                          items: [
                            for (final item in _classes.data!)
                              DropdownMenuItem(
                                value: item.id,
                                child: Text(
                                  item.name,
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ),
                          ],
                          onChanged: (value) =>
                              value == null ? null : _selectClass(value),
                        ),
                ),
                const SizedBox(width: 8),
                FilledButton.tonal(
                  onPressed: _saving || _slots.data == null
                      ? null
                      : _promptSave,
                  child: Text(_saving ? 'Menyimpan...' : 'Simpan semua'),
                ),
              ],
            ),
          ),
          Expanded(
            child: AsyncBody<List<ScheduleSlot>>(
              state: _slots,
              retry: _loadSlots,
              emptyLabel: 'Belum ada slot jadwal. Tambahkan lewat "Slot baru".',
              builder: (items) {
                final sorted = [...items]
                  ..sort((a, b) {
                    final byDay = a.dayOfWeek.compareTo(b.dayOfWeek);
                    return byDay != 0
                        ? byDay
                        : a.periodStart.compareTo(b.periodStart);
                  });
                return ListView.builder(
                  physics: const AlwaysScrollableScrollPhysics(),
                  padding: const EdgeInsets.fromLTRB(16, 12, 16, 88),
                  itemCount: sorted.length,
                  itemBuilder: (context, index) {
                    final slot = sorted[index];
                    return Card(
                      margin: const EdgeInsets.only(bottom: 8),
                      child: ListTile(
                        title: Text(slot.subjectName),
                        subtitle: Text(
                          '${dayLabel(slot.dayOfWeek)} · jam ke-'
                          '${slot.periodStart} (${slot.periodCount} JP)\n'
                          '${slot.teacherName}'
                          '${slot.room.isEmpty ? '' : ' · Ruang ${slot.room}'}',
                        ),
                        isThreeLine: true,
                        trailing: _dirty
                            ? IconButton(
                                tooltip: 'Hapus slot',
                                icon: const Icon(Icons.delete_outline),
                                onPressed: () => _removeSlot(slot),
                              )
                            : null,
                      ),
                    );
                  },
                );
              },
            ),
          ),
        ],
      ),
    ),
  );
}

class _ScheduleSlotForm extends ConsumerStatefulWidget {
  const _ScheduleSlotForm({
    required this.subjects,
    required this.teachers,
    required this.onSubmit,
  });

  final List<(String, String)> subjects;
  final List<(String, String)> teachers;
  final void Function(ScheduleDraftSlot draft) onSubmit;

  @override
  ConsumerState<_ScheduleSlotForm> createState() => _ScheduleSlotFormState();
}

class _ScheduleSlotFormState extends ConsumerState<_ScheduleSlotForm> {
  String _subjectId = '';
  String _teacherId = '';
  int _day = 1;
  final TextEditingController _periodStart = TextEditingController(text: '1');
  final TextEditingController _periodCount = TextEditingController(text: '2');
  final TextEditingController _room = TextEditingController();
  String? _error;

  @override
  void initState() {
    super.initState();
    _subjectId = widget.subjects.first.$1;
    _teacherId = widget.teachers.first.$1;
  }

  @override
  void dispose() {
    _periodStart.dispose();
    _periodCount.dispose();
    _room.dispose();
    super.dispose();
  }

  void _submit() {
    final start = int.tryParse(_periodStart.text.trim()) ?? 0;
    final count = int.tryParse(_periodCount.text.trim()) ?? 0;
    if (start < 1 || count < 1) {
      setState(() => _error = 'Jam ke- dan JP harus ≥ 1.');
      return;
    }
    widget.onSubmit(
      ScheduleDraftSlot(
        subjectId: _subjectId,
        teacherUserId: _teacherId,
        dayOfWeek: _day,
        periodStart: start,
        periodCount: count,
        room: _room.text.trim(),
      ),
    );
    Navigator.pop(context, true);
  }

  @override
  Widget build(BuildContext context) => FormSheet(
    title: 'Slot baru',
    error: _error,
    saving: false,
    onSubmit: _submit,
    submitLabel: 'Tambahkan',
    children: [
      DropdownButtonFormField<String>(
        initialValue: _subjectId,
        isExpanded: true,
        decoration: const InputDecoration(labelText: 'Mapel'),
        items: [
          for (final (id, name) in widget.subjects)
            DropdownMenuItem(value: id, child: Text(name)),
        ],
        onChanged: (value) =>
            value == null ? null : setState(() => _subjectId = value),
      ),
      DropdownButtonFormField<String>(
        initialValue: _teacherId,
        isExpanded: true,
        decoration: const InputDecoration(labelText: 'Guru'),
        items: [
          for (final (id, name) in widget.teachers)
            DropdownMenuItem(value: id, child: Text(name)),
        ],
        onChanged: (value) =>
            value == null ? null : setState(() => _teacherId = value),
      ),
      DropdownButtonFormField<int>(
        initialValue: _day,
        decoration: const InputDecoration(labelText: 'Hari'),
        items: [
          for (final entry in dayLabels.entries)
            DropdownMenuItem(value: entry.key, child: Text(entry.value)),
        ],
        onChanged: (value) =>
            value == null ? null : setState(() => _day = value),
      ),
      FormFieldInput(
        label: 'Jam ke-',
        controller: _periodStart,
        keyboard: TextInputType.number,
      ),
      FormFieldInput(
        label: 'Jumlah JP',
        controller: _periodCount,
        keyboard: TextInputType.number,
      ),
      FormFieldInput(label: 'Ruang', controller: _room, hint: 'opsional'),
    ],
  );
}
