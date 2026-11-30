
export default function Home() {
  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-white dark:bg-black sm:items-start">
        <h1 className="text-5xl font-extrabold tracking-tight text-black dark:text-white sm:text-[5rem]">
          Goodput
        </h1>
        <p className="mt-6 text-2xl text-black dark:text-white">
          Connection established !
        </p>
      </main>
    </div>
  );
}
