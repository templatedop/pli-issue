ALTER TABLE policy_issue.proposal_indexing
ADD COLUMN IF NOT EXISTS spouse_dob DATE;

COMMENT ON COLUMN policy_issue.proposal_indexing.spouse_dob IS
'Spouse date of birth for joint life product calculations, especially product code 1005.';
