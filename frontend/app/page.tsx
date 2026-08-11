export default async function Home() {
  const res = await fetch("http://backend:8080/", { cache: "no-store" });
  const welcome = await res.json();

  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-[#3A6EA5] font-sans">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-[#3A6EA5] sm:items-start">
        <div className="flex flex-col items-center gap-6 text-center sm:items-start sm:text-left">
          <h1 className="max-w-xs text-3xl font-semibold leading-10 tracking-tight text-white">
            {welcome["message"]}
          </h1>

          <p className="max-w-md text-lg leading-8 text-white">
            Please login or register to use this finance tracker.
          </p>
        </div>
      </main>
    </div>
  );
}
