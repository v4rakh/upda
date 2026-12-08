-- the author name is for display and may change at an identity provider, so ownership moves to a stable id.
-- Until now the session username was the only identity, which is why it serves as the id of existing comments.
alter table comments
    add column if not exists author_id text;

update comments
set author_id = author
where author_id is null;

alter table comments
    alter column author_id set not null;

commit;
