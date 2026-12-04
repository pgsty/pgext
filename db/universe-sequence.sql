-- COPY with explicit identities leaves the owned sequence behind the catalog.
DO $repair$
DECLARE
    seq regclass;
    max_id bigint;
    reserved bigint;
    called boolean;
    cache_size bigint;
BEGIN
    LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;
    seq := pg_get_serial_sequence('pgext.universe', 'id')::regclass;
    SELECT max(id) INTO max_id FROM pgext.universe;
    IF seq IS NULL OR max_id IS NULL THEN
        RETURN;
    END IF;

    EXECUTE format('SELECT last_value, is_called FROM %s', seq) INTO reserved, called;
    IF reserved > max_id OR (reserved = max_id AND called) THEN
        RETURN;
    END IF;
    -- Acquire the sequence DDL lock without changing its cache setting. A
    -- direct nextval() can race the table lock; recheck its reservation here.
    SELECT seqcache INTO STRICT cache_size FROM pg_catalog.pg_sequence WHERE seqrelid = seq;
    EXECUTE format('ALTER SEQUENCE %s CACHE %s', seq, cache_size);
    EXECUTE format('SELECT last_value, is_called FROM %s', seq) INTO reserved, called;
    IF reserved < max_id OR (reserved = max_id AND NOT called) THEN
        EXECUTE format('ALTER SEQUENCE %s RESTART WITH %s', seq, max_id + 1);
    END IF;
END
$repair$;
