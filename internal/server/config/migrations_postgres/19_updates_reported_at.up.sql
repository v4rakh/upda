alter table updates add column if not exists reported_at timestamp with time zone;
update updates set reported_at = updated_at where reported_at is null;
alter table updates alter column reported_at set not null;

commit;
