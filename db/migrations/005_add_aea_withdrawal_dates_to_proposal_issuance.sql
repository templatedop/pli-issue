ALTER TABLE policy_issue.proposal_issuance
ADD COLUMN IF NOT EXISTS aea_1 date NULL,
ADD COLUMN IF NOT EXISTS aea_2 date NULL,
ADD COLUMN IF NOT EXISTS aea_3 date NULL;

COMMENT ON COLUMN policy_issue.proposal_issuance.aea_1 IS 'First AEA survival benefit date. Null for non-AEA products.';
COMMENT ON COLUMN policy_issue.proposal_issuance.aea_2 IS 'Second AEA survival benefit date. Null for non-AEA products.';
COMMENT ON COLUMN policy_issue.proposal_issuance.aea_3 IS 'Third AEA survival benefit date. Null for non-AEA products.';
