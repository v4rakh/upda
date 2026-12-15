-- retry_count started at 1 while the invoke task polls retry_count < max retries, so an invocation got one
-- attempt less than configured, and none at all with a maximum of 1. It now counts failed attempts from 0.
alter table action_invocations
    alter column retry_count set default 0;

-- errored rows keep their count, so cleanup still finds them at the maximum
update action_invocations
set retry_count = retry_count - 1
where state != 'error'
  and retry_count > 0;

commit;
