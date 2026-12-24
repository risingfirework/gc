import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../common/async_ui.dart';
import 'eraport_repository.dart';

/// Rekap laporan sekolah read-only: ringkasan nilai rapor per mapel dan
/// rekap hasil CBT. Ekspor Excel tetap lewat web.
class SchoolReportScreen extends ConsumerStatefulWidget {
  const SchoolReportScreen({super.key, required this.schoolId});
  final String schoolId;

  @override
  ConsumerState<SchoolReportScreen> createState() => _SchoolReportScreenState();
}

class _SchoolReportScreenState extends ConsumerState<SchoolReportScreen> {
  LoadState<List<ReportPeriod>> _periods = const LoadState(loading: true);
  String _periodId = '';
  LoadState<List<ReportGradeSummaryRow>> _grades = const LoadState(data: []);
  LoadState<List<CBTSummaryRow>> _cbt = const LoadState(data: []);

  EReportRepository get _repo => ref.read(eReportRepositoryProvider);

  @override
  void initState() {
    super.initState();
    _loadPeriods();
    _loadCbt();
  }

  Future<void> _loadPeriods() async {
    setState(() => _periods = LoadState(data: _periods.data, loading: true));
    try {
      final items = await _repo.periods(widget.schoolId);
      if (!mounted) return;
      setState(() {
        _periods = LoadState.value(items);
        if (_periodId.isEmpty && items.isNotEmpty) {
          _periodId = items.first.id;
        }
      });
      _loadGrades();
    } on Object catch (error) {
      if (mounted) {
        setState(() => _periods = LoadState.failure(apiMessage(error)));
      }
    }
  }

  Future<void> _loadGrades() async {
    if (_periodId.isEmpty) return;
    setState(() => _grades = LoadState(data: _grades.data, loading: true));
    try {
      final items = await _repo.gradeSummary(widget.schoolId, _periodId);
      if (mounted) setState(() => _grades = LoadState.value(items));
    } on Object catch (error) {
      if (mounted) {
        setState(() => _grades = LoadState.failure(apiMessage(error)));
      }
    }
  }

  Future<void> _loadCbt() async {
    setState(() => _cbt = LoadState(data: _cbt.data, loading: true));
    try {
      final items = await _repo.cbtSummary(widget.schoolId);
      if (mounted) setState(() => _cbt = LoadState.value(items));
    } on Object catch (error) {
      if (mounted) setState(() => _cbt = LoadState.failure(apiMessage(error)));
    }
  }

  Widget _table(List<DataRow> rows, List<String> cols) => SingleChildScrollView(
    scrollDirection: Axis.horizontal,
    child: DataTable(
      columns: [for (final c in cols) DataColumn(label: Text(c))],
      rows: rows,
    ),
  );

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const Text('Laporan Sekolah')),
    body: DefaultTabController(
      length: 2,
      child: Column(
        children: [
          TabBar(
            tabs: const [
              Tab(text: 'Nilai Rapor'),
              Tab(text: 'Rekap CBT'),
            ],
            labelColor: Theme.of(context).colorScheme.primary,
          ),
          Expanded(
            child: TabBarView(
              children: [
                Column(
                  children: [
                    AsyncBody<List<ReportPeriod>>(
                      state: _periods,
                      retry: _loadPeriods,
                      emptyLabel: 'Belum ada periode rapor.',
                      builder: (items) => Padding(
                        padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
                        child: DropdownButtonFormField<String>(
                          initialValue: _periodId.isEmpty
                              ? items.first.id
                              : _periodId,
                          isExpanded: true,
                          decoration: const InputDecoration(
                            labelText: 'Periode',
                          ),
                          items: [
                            for (final item in items)
                              DropdownMenuItem(
                                value: item.id,
                                child: Text(item.name),
                              ),
                          ],
                          onChanged: (value) {
                            if (value == null) return;
                            setState(() => _periodId = value);
                            _loadGrades();
                          },
                        ),
                      ),
                    ),
                    Expanded(
                      child: RefreshIndicator(
                        onRefresh: _loadGrades,
                        child: AsyncBody<List<ReportGradeSummaryRow>>(
                          state: _grades,
                          retry: _loadGrades,
                          emptyLabel: 'Tidak ada rekap nilai pada periode ini.',
                          builder: (rows) => SingleChildScrollView(
                            physics: const AlwaysScrollableScrollPhysics(),
                            padding: const EdgeInsets.all(12),
                            child: _table(
                              [
                                for (final r in rows)
                                  DataRow(
                                    cells: [
                                      DataCell(Text(r.className)),
                                      DataCell(Text(r.subjectName)),
                                      DataCell(Text(r.teacherName)),
                                      DataCell(Text('${r.count}')),
                                      DataCell(
                                        Text(r.averageScore.toStringAsFixed(1)),
                                      ),
                                    ],
                                  ),
                              ],
                              ['Kelas', 'Mapel', 'Guru', 'Siswa', 'Rata-rata'],
                            ),
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
                RefreshIndicator(
                  onRefresh: _loadCbt,
                  child: AsyncBody<List<CBTSummaryRow>>(
                    state: _cbt,
                    retry: _loadCbt,
                    emptyLabel: 'Belum ada hasil CBT.',
                    builder: (rows) => SingleChildScrollView(
                      physics: const AlwaysScrollableScrollPhysics(),
                      padding: const EdgeInsets.all(12),
                      child: _table(
                        [
                          for (final r in rows)
                            DataRow(
                              cells: [
                                DataCell(Text(r.examName)),
                                DataCell(Text(r.className)),
                                DataCell(Text(r.subjectName)),
                                DataCell(Text('${r.count}')),
                                DataCell(
                                  Text(r.averageScore.toStringAsFixed(1)),
                                ),
                              ],
                            ),
                        ],
                        ['Ujian', 'Kelas', 'Mapel', 'Peserta', 'Rata-rata'],
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    ),
  );
}
