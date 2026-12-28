-- +goose Up
-- create "leases" table
CREATE TABLE "public"."leases" (
  "name" text NOT NULL,
  "holder_id" text NOT NULL,
  "expires_at" timestamptz NOT NULL,
  PRIMARY KEY ("name")
);
-- create "agent_collections" table
CREATE TABLE "public"."agent_collections" (
  "address" text NOT NULL,
  "name" text NOT NULL,
  "symbol" text NOT NULL,
  "updated_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  "deleted_at" timestamp NULL,
  PRIMARY KEY ("address")
);
-- create index "idx_agent_collections_address" to table: "agent_collections"
CREATE UNIQUE INDEX "idx_agent_collections_address" ON "public"."agent_collections" ("address");
-- create "agent_prompt_templates" table
CREATE TABLE "public"."agent_prompt_templates" (
  "id" uuid NOT NULL,
  "collection_address" text NOT NULL,
  "collection_token_id" numeric NOT NULL,
  "key" text NOT NULL,
  "content" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_agent_prompt_templates_agent_key" to table: "agent_prompt_templates"
CREATE UNIQUE INDEX "idx_agent_prompt_templates_agent_key" ON "public"."agent_prompt_templates" ("collection_address", "collection_token_id", "key");
-- create "agents" table
CREATE TABLE "public"."agents" (
  "id" uuid NOT NULL,
  "collection_token_id" numeric NULL,
  "collection_address" text NULL,
  "proposal_id" numeric NULL,
  "name" text NOT NULL,
  "clone_of" numeric NULL,
  "ens_domain" text NOT NULL,
  "creator" text NOT NULL,
  "owner" text NULL,
  "images" jsonb NULL,
  "attributes" jsonb NULL,
  "updated_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  "deleted_at" timestamp NULL,
  PRIMARY KEY ("id")
);
-- create "bridges" table
CREATE TABLE "public"."bridges" (
  "id" uuid NOT NULL,
  "kind" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_bridges_kind" to table: "bridges"
CREATE INDEX "idx_bridges_kind" ON "public"."bridges" ("kind");
-- create "sync_checkpoints" table
CREATE TABLE "public"."sync_checkpoints" (
  "id" uuid NOT NULL,
  "block" bigint NULL,
  PRIMARY KEY ("id")
);
-- create "slack_messages" table
CREATE TABLE "public"."slack_messages" (
  "slack_channel_id" text NOT NULL,
  "slack_message_ts" text NOT NULL,
  "broker_message_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("slack_channel_id", "slack_message_ts")
);
-- create "slack_conversations" table
CREATE TABLE "public"."slack_conversations" (
  "slack_channel_id" text NOT NULL,
  "slack_thread_ts" text NOT NULL,
  "broker_conversation_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("slack_channel_id", "slack_thread_ts")
);
-- create index "idx_slack_conversation_broker" to table: "slack_conversations"
CREATE UNIQUE INDEX "idx_slack_conversation_broker" ON "public"."slack_conversations" ("broker_conversation_id");
-- create "agent_addresses" table
CREATE TABLE "public"."agent_addresses" (
  "agent_id" uuid NOT NULL,
  "type" text NOT NULL,
  "address" text NOT NULL,
  "updated_at" timestamp NOT NULL,
  "created_at" timestamp NOT NULL,
  PRIMARY KEY ("agent_id", "type")
);
-- create "conversations" table
CREATE TABLE "public"."conversations" (
  "id" uuid NOT NULL,
  "bridge_id" uuid NOT NULL,
  "description" text NULL,
  "status" text NOT NULL DEFAULT 'active',
  "concluded_at" timestamptz NULL,
  "unconcluded_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_conversations_bridge" FOREIGN KEY ("bridge_id") REFERENCES "public"."bridges" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create index "idx_conversations_bridge_id" to table: "conversations"
CREATE INDEX "idx_conversations_bridge_id" ON "public"."conversations" ("bridge_id");
-- create index "idx_conversations_status_updated" to table: "conversations"
CREATE INDEX "idx_conversations_status_updated" ON "public"."conversations" ("status", "updated_at");
-- create "participants" table
CREATE TABLE "public"."participants" (
  "id" uuid NOT NULL,
  "collection_address" text NULL,
  "collection_token_id" numeric NULL,
  "ens_domain" text NULL,
  "display_name" text NULL,
  "lease_id" uuid NULL,
  "lease_until" timestamptz NULL,
  "last_processed_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- create index "idx_participants_collection" to table: "participants"
CREATE UNIQUE INDEX "idx_participants_collection" ON "public"."participants" ("collection_address", "collection_token_id");
-- create index "idx_participants_processing" to table: "participants"
CREATE INDEX "idx_participants_processing" ON "public"."participants" ("lease_until", "last_processed_at");
-- create "conversation_memory_bindings" table
CREATE TABLE "public"."conversation_memory_bindings" (
  "conversation_id" uuid NOT NULL,
  "participant_id" uuid NOT NULL,
  "memory_session_id" uuid NOT NULL,
  "bound_at" timestamptz NOT NULL,
  PRIMARY KEY ("conversation_id", "participant_id"),
  CONSTRAINT "fk_conversation_memory_bindings_conversation" FOREIGN KEY ("conversation_id") REFERENCES "public"."conversations" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_conversation_memory_bindings_participant" FOREIGN KEY ("participant_id") REFERENCES "public"."participants" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create "conversation_messages" table
CREATE TABLE "public"."conversation_messages" (
  "id" uuid NOT NULL,
  "conversation_id" uuid NOT NULL,
  "participant_id" uuid NOT NULL,
  "content" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_conversation_messages_conversation" FOREIGN KEY ("conversation_id") REFERENCES "public"."conversations" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_conversation_messages_participant" FOREIGN KEY ("participant_id") REFERENCES "public"."participants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- create index "idx_messages_conv_time" to table: "conversation_messages"
CREATE INDEX "idx_messages_conv_time" ON "public"."conversation_messages" ("conversation_id", "created_at");
-- create "conversation_participants" table
CREATE TABLE "public"."conversation_participants" (
  "conversation_id" uuid NOT NULL,
  "participant_id" uuid NOT NULL,
  "joined_at" timestamptz NOT NULL,
  PRIMARY KEY ("conversation_id", "participant_id"),
  CONSTRAINT "fk_conversation_participants_conversation" FOREIGN KEY ("conversation_id") REFERENCES "public"."conversations" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_conversation_participants_participant" FOREIGN KEY ("participant_id") REFERENCES "public"."participants" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- create "slack_agents" table
CREATE TABLE "public"."slack_agents" (
  "collection_address" text NOT NULL,
  "collection_token_id" bigint NOT NULL,
  "ens_domain" text NOT NULL,
  "role" text NOT NULL,
  "icon_image_cid" text NULL,
  "owner_wallet" text NOT NULL,
  "broker_participant_id" uuid NULL,
  PRIMARY KEY ("collection_address", "collection_token_id")
);
-- create "slack_channels" table
CREATE TABLE "public"."slack_channels" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "description" text NULL,
  PRIMARY KEY ("id")
);
-- create "slack_channel_agents" table
CREATE TABLE "public"."slack_channel_agents" (
  "slack_channel_id" text NOT NULL,
  "slack_agent_collection_address" text NOT NULL,
  "slack_agent_collection_token_id" bigint NOT NULL,
  PRIMARY KEY ("slack_channel_id", "slack_agent_collection_address", "slack_agent_collection_token_id"),
  CONSTRAINT "fk_slack_channel_agents_slack_agent" FOREIGN KEY ("slack_agent_collection_address", "slack_agent_collection_token_id") REFERENCES "public"."slack_agents" ("collection_address", "collection_token_id") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "fk_slack_channel_agents_slack_channel" FOREIGN KEY ("slack_channel_id") REFERENCES "public"."slack_channels" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);
-- create "slack_users" table
CREATE TABLE "public"."slack_users" (
  "id" text NOT NULL,
  "name" text NOT NULL,
  "real_name" text NOT NULL,
  "wallet_address" text NULL,
  "paired_human_agent_collection_address" text NULL,
  "paired_human_agent_collection_token_id" bigint NULL,
  "broker_participant_id" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "uni_slack_users_wallet_address" UNIQUE ("wallet_address"),
  CONSTRAINT "fk_slack_users_paired_human_agent" FOREIGN KEY ("paired_human_agent_collection_address", "paired_human_agent_collection_token_id") REFERENCES "public"."slack_agents" ("collection_address", "collection_token_id") ON UPDATE CASCADE ON DELETE SET NULL
);
-- create index "idx_paired_slack_user_to_human_agent_collection" to table: "slack_users"
CREATE UNIQUE INDEX "idx_paired_slack_user_to_human_agent_collection" ON "public"."slack_users" ("paired_human_agent_collection_address", "paired_human_agent_collection_token_id");
-- create "slack_channel_users" table
CREATE TABLE "public"."slack_channel_users" (
  "slack_channel_id" text NOT NULL,
  "slack_user_id" text NOT NULL,
  PRIMARY KEY ("slack_channel_id", "slack_user_id"),
  CONSTRAINT "fk_slack_channel_users_slack_channel" FOREIGN KEY ("slack_channel_id") REFERENCES "public"."slack_channels" ("id") ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT "fk_slack_channel_users_slack_user" FOREIGN KEY ("slack_user_id") REFERENCES "public"."slack_users" ("id") ON UPDATE CASCADE ON DELETE CASCADE
);

-- +goose Down
-- reverse: create "slack_channel_users" table
DROP TABLE "public"."slack_channel_users";
-- reverse: create index "idx_paired_slack_user_to_human_agent_collection" to table: "slack_users"
DROP INDEX "public"."idx_paired_slack_user_to_human_agent_collection";
-- reverse: create "slack_users" table
DROP TABLE "public"."slack_users";
-- reverse: create "slack_channel_agents" table
DROP TABLE "public"."slack_channel_agents";
-- reverse: create "slack_channels" table
DROP TABLE "public"."slack_channels";
-- reverse: create "slack_agents" table
DROP TABLE "public"."slack_agents";
-- reverse: create "conversation_participants" table
DROP TABLE "public"."conversation_participants";
-- reverse: create index "idx_messages_conv_time" to table: "conversation_messages"
DROP INDEX "public"."idx_messages_conv_time";
-- reverse: create "conversation_messages" table
DROP TABLE "public"."conversation_messages";
-- reverse: create "conversation_memory_bindings" table
DROP TABLE "public"."conversation_memory_bindings";
-- reverse: create index "idx_participants_processing" to table: "participants"
DROP INDEX "public"."idx_participants_processing";
-- reverse: create index "idx_participants_collection" to table: "participants"
DROP INDEX "public"."idx_participants_collection";
-- reverse: create "participants" table
DROP TABLE "public"."participants";
-- reverse: create index "idx_conversations_status_updated" to table: "conversations"
DROP INDEX "public"."idx_conversations_status_updated";
-- reverse: create index "idx_conversations_bridge_id" to table: "conversations"
DROP INDEX "public"."idx_conversations_bridge_id";
-- reverse: create "conversations" table
DROP TABLE "public"."conversations";
-- reverse: create "agent_addresses" table
DROP TABLE "public"."agent_addresses";
-- reverse: create index "idx_slack_conversation_broker" to table: "slack_conversations"
DROP INDEX "public"."idx_slack_conversation_broker";
-- reverse: create "slack_conversations" table
DROP TABLE "public"."slack_conversations";
-- reverse: create "slack_messages" table
DROP TABLE "public"."slack_messages";
-- reverse: create "sync_checkpoints" table
DROP TABLE "public"."sync_checkpoints";
-- reverse: create index "idx_bridges_kind" to table: "bridges"
DROP INDEX "public"."idx_bridges_kind";
-- reverse: create "bridges" table
DROP TABLE "public"."bridges";
-- reverse: create "agents" table
DROP TABLE "public"."agents";
-- reverse: create index "idx_agent_prompt_templates_agent_key" to table: "agent_prompt_templates"
DROP INDEX "public"."idx_agent_prompt_templates_agent_key";
-- reverse: create "agent_prompt_templates" table
DROP TABLE "public"."agent_prompt_templates";
-- reverse: create index "idx_agent_collections_address" to table: "agent_collections"
DROP INDEX "public"."idx_agent_collections_address";
-- reverse: create "agent_collections" table
DROP TABLE "public"."agent_collections";
-- reverse: create "leases" table
DROP TABLE "public"."leases";
