alter table comments
    drop column if exists author_id;

commit;
