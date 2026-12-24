import 'dart:convert';
import 'dart:io';

import 'package:image_picker/image_picker.dart';

/// Memilih satu gambar dari galeri; mengembalikan berkasnya atau null bila
/// pengguna membatalkan.
Future<File?> pickImageFromGallery() async {
  final picked = await ImagePicker().pickImage(
    source: ImageSource.gallery,
    maxWidth: 1600,
    imageQuality: 82,
  );
  return picked == null ? null : File(picked.path);
}

/// Membaca gambar menjadi data-URI `data:image/...;base64,...` yang dipakai
/// endpoint sanggahan guru (batas ~6 MB ditegakkan server).
Future<String> imageToDataUri(File file) async {
  final bytes = await file.readAsBytes();
  final ext = file.path.split('.').last.toLowerCase();
  final mime = switch (ext) {
    'png' => 'image/png',
    'webp' => 'image/webp',
    'gif' => 'image/gif',
    _ => 'image/jpeg',
  };
  return 'data:$mime;base64,${base64Encode(bytes)}';
}
