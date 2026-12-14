# Execution Queue

SQLite persists pending sessions. Sessions execute sequentially; interruption requires explicit restart approval. REST controls state, SSE reports progress, and emergency stop is mandatory. Queue behavior is deferred.
