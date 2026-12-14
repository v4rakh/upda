-- the enqueue and invoke tasks poll these tables by state on every tick, oldest first
create index if not exists idx_events_state_created_at on events (state, created_at);
create index if not exists idx_action_invocations_state_created_at on action_invocations (state, created_at);

-- deleting an action cascades through action_invocations, and an update's comments are listed by update
create index if not exists idx_action_invocations_action_id on action_invocations (action_id);
create index if not exists idx_comments_update_id_created_at on comments (update_id, created_at);

commit;
