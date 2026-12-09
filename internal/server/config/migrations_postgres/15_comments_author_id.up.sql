alter table comments
    add column if not exists author_id text;

update comments
set author_id = author
where author_id is null;

alter table comments
    alter column author_id set not null;

commit;
