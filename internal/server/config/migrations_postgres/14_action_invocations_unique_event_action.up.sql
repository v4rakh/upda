-- keep the oldest invocation per event and action, so the constraint below can be added
delete
from action_invocations
where id in (select id
             from (select id,
                          row_number() over (partition by event_id, action_id order by created_at, id) as rn
                   from action_invocations) duplicates
             where duplicates.rn > 1);

alter table action_invocations
    add constraint uni_action_invocations_event_action unique (event_id, action_id);

commit;
