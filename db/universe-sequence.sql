-- COPY with explicit identities leaves the owned sequence behind the catalog.
DO $repair$
DECLARE
    seq regclass;
    max_id bigint;
    reserved bigint;
    called boolean;
    cache_size bigint;
    increment_by bigint;
    restart_id bigint;
BEGIN
    LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;
    seq := pg_get_serial_sequence('pgext.universe', 'id')::regclass;
    SELECT max(id) INTO max_id FROM pgext.universe;
    IF seq IS NULL OR max_id IS NULL THEN
        RETURN;
    END IF;

    SELECT seqcache, seqincrement INTO STRICT cache_size, increment_by
    FROM pg_catalog.pg_sequence WHERE seqrelid = seq;
    EXECUTE format('SELECT last_value, is_called FROM %s', seq) INTO reserved, called;
    IF (NOT called AND reserved > max_id) OR (called AND reserved >= max_id AND cache_size = 1) THEN
        RETURN;
    END IF;
    -- Acquire the sequence DDL lock without changing its cache setting. A
    -- direct nextval() can race the table lock; recheck its reservation here.
    EXECUTE format('ALTER SEQUENCE %s CACHE %s', seq, cache_size);
    EXECUTE format('SELECT last_value, is_called FROM %s', seq) INTO reserved, called;
    -- With caching, another backend may still hold numbers below max(id)
    -- even when last_value is higher. RESTART discards those reservations.
    restart_id := greatest(max_id + 1, reserved + CASE WHEN called THEN increment_by ELSE 0 END);
    EXECUTE format('ALTER SEQUENCE %s RESTART WITH %s', seq, restart_id);
END
$repair$;
