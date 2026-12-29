CREATE TABLE eklaim_pertukaran_log (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    no_rawat VARCHAR(20) NULL,
    no_sep VARCHAR(40) NOT NULL,
    metode VARCHAR(60) NOT NULL,
    sukses BOOLEAN NOT NULL DEFAULT FALSE,
    request_json LONGTEXT NOT NULL,
    response_json LONGTEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_eklaim_pertukaran_sep (no_sep, created_at),
    INDEX idx_eklaim_pertukaran_rawat (no_rawat, created_at),
    INDEX idx_eklaim_pertukaran_metode (metode, created_at)
);
