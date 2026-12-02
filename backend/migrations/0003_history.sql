-- Prompt history + Skill library persistence.
ALTER TABLE prompts
  ADD COLUMN title TEXT NOT NULL DEFAULT '',
  ADD COLUMN provider TEXT NOT NULL DEFAULT '',
  ADD COLUMN iterations INT NOT NULL DEFAULT 0,
  ADD COLUMN analysis JSONB,
  ADD COLUMN before_total INT,
  ADD COLUMN before_detail JSONB;

-- Deleting a prompt must not delete Skills generated from it.
ALTER TABLE skills DROP CONSTRAINT skills_source_prompt_id_fkey;
ALTER TABLE skills ADD CONSTRAINT skills_source_prompt_id_fkey
  FOREIGN KEY (source_prompt_id) REFERENCES prompts(id) ON DELETE SET NULL;

-- Skill file content lives in the DB for now; storage_key is reserved for S3 later.
ALTER TABLE skill_files ADD COLUMN content TEXT;
ALTER TABLE skill_files ALTER COLUMN storage_key DROP NOT NULL;
