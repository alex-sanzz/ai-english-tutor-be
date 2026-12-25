SET local check_function_bodies = off;

CREATE TABLE "public"."chats" (
  "id"              uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "message"         text                     NOT NULL,
  "session_room_id" uuid                     NOT NULL,
  "received_time"   timestamp with time zone NOT NULL DEFAULT now(),
  "created_at"      timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at"      timestamp with time zone NOT NULL DEFAULT now(),
  "role"            character varying(255),
  CONSTRAINT "chats_pkey" PRIMARY KEY (id)
);

ALTER TABLE "public"."chats"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."conversation_questions" (
  "id"              uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "question"        text                     NOT NULL,
  "answer"          text,
  "review_result"   text,
  "session_room_id" uuid,
  "answered_at"     timestamp with time zone,
  "created_at"      timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "conversation_questions_pkey" PRIMARY KEY (id)
);

ALTER TABLE "public"."conversation_questions"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."refresh_tokens" (
  "id"         uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "user_id"    uuid                     NOT NULL,
  "token"      text                     NOT NULL,
  "expires_at" timestamp with time zone NOT NULL,
  "created_at" timestamp with time zone NOT NULL DEFAULT now(),
  "revoked_at" timestamp with time zone,
  CONSTRAINT "refresh_tokens_pkey" PRIMARY KEY (id)
);

ALTER TABLE "public"."refresh_tokens"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."room_types" (
  "type" character varying(255) NOT NULL,
  CONSTRAINT "room_types_pkey" PRIMARY KEY (TYPE)
);

ALTER TABLE "public"."room_types"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."schema_migrations" (
  "version" bigint  NOT NULL,
  "dirty"   boolean NOT NULL,
  CONSTRAINT "schema_migrations_pkey" PRIMARY KEY (VERSION)
);

ALTER TABLE "public"."schema_migrations"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."session_rooms" (
  "id"               uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "created_at"       timestamp with time zone NOT NULL DEFAULT now(),
  "last_active_at"   timestamp with time zone NOT NULL DEFAULT now(),
  "user_id"          uuid,
  "room_type_id"     character varying(255),
  "topic"            text,
  "icon"             character varying(255),
  "detailed_context" character varying(255)   DEFAULT ''::character varying,
  CONSTRAINT "session_rooms_pkey" PRIMARY KEY (id),
  CONSTRAINT "unique_user_room_topic" UNIQUE (user_id, room_type_id, topic)
);

ALTER TABLE "public"."session_rooms"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."subcriptions" (
  "id"             uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "user_id"        uuid                     NOT NULL,
  "purchase_token" text                     NOT NULL,
  "purchase_time"  timestamp with time zone NOT NULL,
  "expiry_at"      timestamp with time zone NOT NULL,
  "auto_renewing"  boolean                  NOT NULL,
  "created_at"     timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "subcriptions_pkey" PRIMARY KEY (id)
);

ALTER TABLE "public"."subcriptions"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "public"."users" (
  "id"         uuid                     NOT NULL DEFAULT gen_random_uuid(),
  "email"      character varying(255)   NOT NULL,
  "name"       character varying(255)   NOT NULL,
  "created_at" timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "users_email_key" UNIQUE (email),
  CONSTRAINT "users_pkey" PRIMARY KEY (id)
);

ALTER TABLE "public"."users"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION public.check_if_the_session_room_has_empty_message (
  p_session_room_id uuid
)
  RETURNS boolean
  LANGUAGE plpgsql
  AS $function$BEGIN
  RETURN EXISTS(     
      SELECT 1 FROM public.chats WHERE session_room_id = p_session_room_id   
  );
END;$function$;

CREATE OR REPLACE FUNCTION public.handle_new_user()
  RETURNS TRIGGER
  LANGUAGE plpgsql
  SECURITY DEFINER
  SET search_path TO ''
  AS $function$
BEGIN
   -- new comes from auth.users data in this case
  INSERT INTO public.users (
    id,
    name,
    email,
    created_at 
  ) VALUES (
    NEW.id,
    NEW.email,
    COALESCE(
        NEW.raw_user_meta_data ->> 'full_name',
        NEW.raw_user_meta_data ->> 'name'
    ),
    NEW.created_at

  )
  ON CONFLICT (id) DO NOTHING; 
  -- This is essential, since postgres usually use returned value to insert 
  -- But since this is after not before insert, you can use return null instead  
  RETURN NEW; 
END;    
$function$;

CREATE OR REPLACE FUNCTION public.reset_session_messages_retain_first (
  p_session_room_id text
)
  RETURNS void
  LANGUAGE plpgsql
  AS $function$BEGIN
  DELETE FROM chats WHERE session_id = session_id AND id != (
    SELECT id
        FROM messages
        WHERE session_room_id = p_session_room_id
        ORDER BY created_at ASC, id ASC
        LIMIT 1
  );
END;$function$;

CREATE OR REPLACE FUNCTION public.rls_auto_enable()
  RETURNS event_trigger
  LANGUAGE plpgsql
  SECURITY DEFINER
  SET search_path TO 'pg_catalog'
  AS $function$
DECLARE
  cmd record;
  tbl name;
BEGIN
  FOR cmd IN
    SELECT *
    FROM pg_event_trigger_ddl_commands()
    WHERE command_tag IN ('CREATE TABLE', 'CREATE TABLE AS', 'SELECT INTO')
      AND object_type IN ('table','partitioned table')
  LOOP
     IF cmd.schema_name IS NOT NULL AND cmd.schema_name IN ('public') AND cmd.schema_name NOT IN ('pg_catalog','information_schema') AND cmd.schema_name NOT LIKE 'pg_toast%' AND cmd.schema_name NOT LIKE 'pg_temp%' THEN
      BEGIN
        SELECT c.relname INTO tbl FROM pg_catalog.pg_class c WHERE c.oid = cmd.objid;
        EXECUTE format('alter table if exists %I.%I enable row level security', cmd.schema_name, tbl);
        RAISE LOG 'rls_auto_enable: enabled RLS on %', cmd.object_identity;
      EXCEPTION
        WHEN OTHERS THEN
          RAISE LOG 'rls_auto_enable: failed to enable RLS on %', cmd.object_identity;
      END;
     ELSE
        RAISE LOG 'rls_auto_enable: skip % (either system schema or not in enforced list: %.)', cmd.object_identity, cmd.schema_name;
     END IF;
  END LOOP;
END;
$function$;

ALTER TABLE "public"."session_rooms"
  ADD CONSTRAINT "fk_session_room_room_type" FOREIGN KEY (room_type_id) REFERENCES public.room_types(TYPE);

ALTER TABLE "public"."chats"
  ADD CONSTRAINT "fk_session_room" FOREIGN KEY (session_room_id) REFERENCES public.session_rooms(id) ON DELETE CASCADE;

ALTER TABLE "public"."conversation_questions"
  ADD CONSTRAINT "fk_conversation_question_session_room" FOREIGN KEY (session_room_id) REFERENCES public.session_rooms(id) ON DELETE CASCADE;

ALTER TABLE "public"."refresh_tokens"
  ADD CONSTRAINT "refresh_tokens_user_id_fkey" FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

ALTER TABLE "public"."session_rooms"
  ADD CONSTRAINT "fk_session_room_user" FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

ALTER TABLE "public"."subcriptions"
  ADD CONSTRAINT "fk_subcription_user_table" FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

CREATE TRIGGER on_auth_user_created
  AFTER INSERT ON auth.users
  FOR EACH ROW
  EXECUTE FUNCTION public.handle_new_user();

CREATE POLICY "Enable insert for authenticated users only" ON "public"."chats"
  FOR INSERT
  TO "authenticated"
  WITH CHECK (true);

CREATE POLICY "Enable read access for all users" ON "public"."chats"
  FOR SELECT
  TO PUBLIC
  USING (true);

CREATE POLICY "Enable delete for users based on user_id" ON "public"."session_rooms"
  FOR DELETE
  TO PUBLIC
  USING ((( SELECT auth.uid() AS uid) = user_id));

CREATE POLICY "Enable insert for authenticated users only" ON "public"."session_rooms"
  FOR INSERT
  TO "authenticated"
  WITH CHECK (true);

CREATE POLICY "Enable read access for all users" ON "public"."session_rooms"
  FOR SELECT
  TO PUBLIC
  USING (true);

CREATE EVENT TRIGGER "ensure_rls"
  ON ddl_command_end
  WHEN TAG IN ('CREATE TABLE', 'CREATE TABLE AS', 'SELECT INTO')
  EXECUTE FUNCTION "public"."rls_auto_enable"();

GRANT EXECUTE ON FUNCTION "public"."check_if_the_session_room_has_empty_message"(uuid) TO PUBLIC, "anon", "authenticated";

REVOKE ALL ON FUNCTION "public"."check_if_the_session_room_has_empty_message"(uuid) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."check_if_the_session_room_has_empty_message"(uuid) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."check_if_the_session_room_has_empty_message"(uuid) TO "service_role";

GRANT EXECUTE ON FUNCTION "public"."handle_new_user"() TO PUBLIC, "anon", "authenticated";

REVOKE ALL ON FUNCTION "public"."handle_new_user"() FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."handle_new_user"() TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."handle_new_user"() TO "service_role";

GRANT EXECUTE ON FUNCTION "public"."reset_session_messages_retain_first"(text) TO PUBLIC, "anon", "authenticated";

REVOKE ALL ON FUNCTION "public"."reset_session_messages_retain_first"(text) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."reset_session_messages_retain_first"(text) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."reset_session_messages_retain_first"(text) TO "service_role";

GRANT EXECUTE ON FUNCTION "public"."rls_auto_enable"() TO PUBLIC, "anon", "authenticated";

REVOKE ALL ON FUNCTION "public"."rls_auto_enable"() FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."rls_auto_enable"() TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."rls_auto_enable"() TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."chats" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."chats" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."chats" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."chats" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."conversation_questions" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."conversation_questions" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."conversation_questions" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."conversation_questions" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."refresh_tokens" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."refresh_tokens" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."refresh_tokens" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."refresh_tokens" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."room_types" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."room_types" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."room_types" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."room_types" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."schema_migrations" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."schema_migrations" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."schema_migrations" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."schema_migrations" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."session_rooms" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."session_rooms" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."session_rooms" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."session_rooms" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."subcriptions" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."subcriptions" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."subcriptions" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."subcriptions" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."users" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."users" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."users" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."users" TO "service_role";

