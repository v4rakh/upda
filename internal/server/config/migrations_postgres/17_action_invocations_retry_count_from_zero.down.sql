alter table action_invocations
    alter column retry_count set default 1;

update action_invocations
set retry_count = retry_count + 1
where state != 'error';

commit;
