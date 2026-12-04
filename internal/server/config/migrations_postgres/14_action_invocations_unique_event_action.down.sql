alter table action_invocations
    drop constraint if exists uni_action_invocations_event_action;

commit;
