-- jadwal.sql : jalankan SEKALI di Supabase > SQL Editor
-- Menambah tabel jadwal karyawan + kolom "replaced_by" (pengganti shift) di tabel attendance.
-- Aman dijalankan ulang.

do $$
declare t text;
begin
  -- samakan tipe kolom dengan employees.id (uuid / bigint, apa pun yang dipakai)
  select format_type(atttypid, atttypmod) into t
  from pg_attribute
  where attrelid = 'public.employees'::regclass and attname = 'id' and not attisdropped;

  -- siapa yang menggantikan karyawan ini pada shift tersebut (null = tidak digantikan)
  execute format(
    'alter table public.attendance add column if not exists replaced_by %s references public.employees(id) on delete set null', t);

  execute format($f$
    create table if not exists public.schedules (
      id uuid primary key default gen_random_uuid(),
      employee_id %s not null references public.employees(id) on delete cascade,
      work_date date not null,
      shift_type text not null check (shift_type in ('pagi','malam')),
      status text not null default 'hadir' check (status in ('hadir','izin','sakit')),
      note text,
      created_at timestamptz not null default now(),
      unique (employee_id, work_date, shift_type)
    )$f$, t);
end $$;

-- akses sama terbukanya dengan tabel lain (aplikasi memakai anon key)
alter table public.schedules enable row level security;
drop policy if exists schedules_all on public.schedules;
create policy schedules_all on public.schedules for all using (true) with check (true);

-- realtime untuk dashboard admin (diabaikan jika sudah terdaftar)
do $$ begin
  alter publication supabase_realtime add table public.schedules;
exception when others then null;
end $$;
