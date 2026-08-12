"use client";

import { useState } from "react";
import Link from "next/link";

const toggle = ["Login", "Register"];
const message = [
  "Don't have an user account? Click here to register.",
  "Already have an user account? Click here to login.",
];

export default function Login() {
  const [stateIndex, setStateIndex] = useState(0);

  function flipIndex(e: React.MouseEvent<HTMLAnchorElement>) {
    e.preventDefault();
    setStateIndex((prev) => (prev === 0 ? 1 : 0));
  }

  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-[#3A6EA5] font-sans">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-[#3A6EA5] sm:items-start">
        <div className="flex flex-col items-center gap-6 text-center sm:items-start sm:text-left">
          <h1 className="max-w-xs text-3xl font-semibold leading-10 tracking-tight text-white">
            {toggle[stateIndex]}
          </h1>

          <form>
            <div className="space-y-12">
              <div className="border-b border-white/10 pb-12">
                <div className="mt-4 grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                  <div className="sm:col-span-4">
                    <label
                      htmlFor="username"
                      className="block text-sm/6 font-medium text-white"
                    >
                      Email
                    </label>
                    <div className="mt-2">
                      <div
                        className="flex items-center rounded-md bg-white/9 pl-3 outline-1 -outline-offset-1 outline-white/10
                        focus-within:outline-2 focus-within:-outline-offset-2 focus-within:outline-indigo-500"
                      >
                        <input
                          id="email"
                          type="email"
                          name="email"
                          className="block min-w-0 grow bg-transparent py-3 pr-3 pl-1 text-base text-white focus:outline-none
                          sm:text-sm/6 sm:py-1.5"
                        />
                      </div>
                    </div>
                  </div>
                </div>

                <div className="mt-4 grid grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
                  <div className="sm:col-span-4">
                    <label
                      htmlFor="password"
                      className="block text-sm/6 font-medium text-white"
                    >
                      Password
                    </label>
                    <div className="mt-2">
                      <div
                        className="flex items-center rounded-md bg-white/9 pl-3 outline-1 -outline-offset-1 outline-white/10
                      focus-within:outline-2 focus-within:-outline-offset-2 focus-within:outline-indigo-500"
                      >
                        <input
                          id="password"
                          type="password"
                          name="password"
                          className="block min-w-0 grow bg-transparent py-3 pr-3 pl-1 text-base text-white focus:outline-none
                          sm:text-sm/6 sm:py-1.5"
                        />
                      </div>
                    </div>
                  </div>
                </div>

                <div className="mt-8 flex items-center justify-center gap-x-6 sm:justify-start">
                  <button
                    type="submit"
                    className="rounded-md bg-gray-300 hover:bg-gray-400 text-black px-12 py-4 text-sm focus-visible:outline-2
                    focus-visible:outline-offset-2 focus-visible:outline-indigo-500 sm:py-2"
                  >
                    {toggle[stateIndex].toUpperCase()}
                  </button>
                </div>
              </div>
            </div>
          </form>

          <p>
            <a href="#" onClick={flipIndex} className="hover:underline">
              {message[stateIndex]}
            </a>
          </p>
        </div>
      </main>
    </div>
  );
}
