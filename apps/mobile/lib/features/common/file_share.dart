import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../../core/network/api_client.dart';

/// Nama berkas PDF yang aman untuk sistem berkas.
String safePdfFileName(String base) {
  final cleaned = base.replaceAll(RegExp(r'[^A-Za-z0-9._-]'), '_');
  if (cleaned.isEmpty) return 'dokumen.pdf';
  return cleaned.toLowerCase().endsWith('.pdf') ? cleaned : '$cleaned.pdf';
}

/// Mengunduh PDF dari API dan menyimpannya di [dir]; mengembalikan berkasnya.
Future<File> savePdfBytes(
  ApiClient api,
  String path,
  Directory dir,
  String fileName,
) async {
  final bytes = await api.getBytes(path);
  if (bytes.isEmpty) {
    throw const ApiFailure('Berkas kosong atau tidak tersedia.');
  }
  final file = File('${dir.path}/${safePdfFileName(fileName)}');
  await file.writeAsBytes(bytes, flush: true);
  return file;
}

/// Membuka dialog berbagi (simpan/kirim) untuk berkas PDF.
Future<void> sharePdfFile(File file) async {
  await SharePlus.instance.share(
    ShareParams(
      files: [XFile(file.absolute.path, mimeType: 'application/pdf')],
      subject: file.uri.pathSegments.last,
    ),
  );
}

/// Alur lengkap: unduh ke direktori sementara lalu bagikan.
/// Mengembalikan pesan error atau null bila berhasil.
Future<String?> downloadAndSharePdf(
  ApiClient api,
  String path,
  String name,
) async {
  try {
    final dir = await getTemporaryDirectory();
    final file = await savePdfBytes(api, path, dir, name);
    await sharePdfFile(file);
    return null;
  } on Object catch (error) {
    debugPrint('downloadAndSharePdf gagal: $error');
    return error is ApiFailure ? error.message : 'Gagal mengunduh berkas.';
  }
}
