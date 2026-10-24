-- DB_*: konfigurasi sidebar saja. Transaksi menggunakan tabel SIMRS yang sudah tersedia (catatan_pasien).
UPDATE sidebar_pasien target
LEFT JOIN sidebar_pasien pemilik
 ON pemilik.kode_sidebar='catatan_pasien' AND pemilik.id<>target.id
LEFT JOIN sidebar_pasien kandidat
 ON kandidat.nama_sidebar='Catatan Pasien' AND kandidat.id<target.id
SET target.kode_sidebar='catatan_pasien',target.updated_at=NOW()
WHERE target.nama_sidebar='Catatan Pasien' AND pemilik.id IS NULL AND kandidat.id IS NULL;

INSERT INTO sidebar_pasien (kode_sidebar,nama_sidebar,ikon,daftar_modul,urutan,aktif,created_at,updated_at)
SELECT 'catatan_pasien','Catatan Pasien','StickyNote',JSON_ARRAY('IGD/UGD','Rawat Jalan','Rawat Inap'),15,TRUE,NOW(),NOW()
WHERE NOT EXISTS(SELECT 1 FROM sidebar_pasien WHERE kode_sidebar='catatan_pasien' OR nama_sidebar='Catatan Pasien');

UPDATE sidebar_pasien
SET nama_sidebar='Catatan Pasien',ikon='StickyNote',daftar_modul=JSON_ARRAY('IGD/UGD','Rawat Jalan','Rawat Inap'),aktif=TRUE,updated_at=NOW()
WHERE kode_sidebar='catatan_pasien';

