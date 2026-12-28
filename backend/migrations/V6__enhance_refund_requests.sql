-- V6__enhance_refund_requests.sql
-- Additive, nullable columns for bank transfer refund details, private Cloudinary proof,
-- structured rejection reason codes, and user resubmit workflow.

ALTER TABLE refund_requests
  ADD COLUMN bank_bin VARCHAR(20) NULL,
  ADD COLUMN bank_name VARCHAR(150) NULL,
  ADD COLUMN bank_short_name VARCHAR(80) NULL,
  ADD COLUMN bank_logo_url VARCHAR(500) NULL,
  ADD COLUMN bank_account_no VARCHAR(50) NULL,
  ADD COLUMN bank_account_name VARCHAR(150) NULL,
  ADD COLUMN proof_public_id VARCHAR(255) NULL,
  ADD COLUMN proof_format VARCHAR(20) NULL,
  ADD COLUMN proof_uploaded_at DATETIME(6) NULL,
  ADD COLUMN rejection_reason_code VARCHAR(50) NULL,
  ADD COLUMN updated_at DATETIME(6) NULL;
