USE ktb_glo;

CREATE TABLE IF NOT EXISTS loan_applications (
  application_id CHAR(36)     NOT NULL,
  full_name      VARCHAR(1400) NOT NULL, -- encrypted, longer than plain text 
  -- max=255 แต่ว่าเนื่องจากมันต้อง encryption เลยต้องขยายให้สูงขึ้น จาก 255 -> 255 chars * 4 bytes + (nouse 12 bytes + tag 16 bytes) = 1048 bytes
  -- แปลงเป็น base64 (มันจะเอาทุก 3 bytes ให้เป็น 4 bytes) -> 1048/3 = 349.33 ปัด 350 แล้วเอา 350 * 4 bytes = 1400
  monthly_income DOUBLE       NULL,
  loan_amount    DOUBLE       NULL,
  loan_purpose   VARCHAR(32)  NULL,
  age            BIGINT       NULL,
  phone_number   VARCHAR(512) NULL,     -- encrypted
  email          VARCHAR(512) NULL,     -- encrypted
  eligible       TINYINT(1)   NULL,
  reason         VARCHAR(255) NULL,
  `timestamp`    DATETIME(3)  NULL,
  PRIMARY KEY (application_id),
  INDEX idx_loan_applications_eligible (eligible),
  INDEX idx_loan_applications_loan_purpose (loan_purpose),
  INDEX idx_loan_applications_timestamp (`timestamp`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
