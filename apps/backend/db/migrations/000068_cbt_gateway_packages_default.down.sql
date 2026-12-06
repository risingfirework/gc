BEGIN;
-- Nilai lama tidak dapat direkonstruksi dengan aman; biarkan kebijakan yang
-- aktif tetap dipakai bila migration perlu ditandai mundur secara administratif.
COMMIT;
