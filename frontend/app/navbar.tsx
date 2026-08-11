"use client";

import Link from "next/link";
import { useState } from "react";

export default function Navbar() {
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);
  const toggleMobileMenu = () => {
    setIsMobileMenuOpen(!isMobileMenuOpen);
  };
  const appName = "Personal Finance Tracker GO";

  return (
    <div>
      <nav
        className="
            block w-full max-w-screen px-4 py-4 mx-auto bg-[#c0c0c0] bg-opacity-100 sticky top-3 shadow lg:px-8
            backdrop-blue-lg backdrop-saturate-150 z-[9999] font-sans
        "
      >
        <div className="container flex flex-wrap items-center justify-between mx-auto text-slate-800">
          <Link
            href="/"
            className="mr-4 block cursor-pointer py-1.5 text-black font-bold text-2x1"
          >
            {appName}
          </Link>
          <div className="lg:hidden">
            <button
              className="relative ml-auto h-6 max-h-[40px] w-6 max-w-[40px] select-none rounded-lg text-center
                            align-middle text-xs font-medium uppercase text-inherit transition-all hover:bg-transparent
                            focus:bg-transparent active:bg-transparent disabled:pointer-events-none disabled:opacity-50
                            disabled:shadow-none"
              type="button"
              onClick={toggleMobileMenu}
            >
              <span className="absolute transform -translate-x-1/2 -translate-y-1/2 top-1/2 left-1/2">
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  className="w-8 h-8"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    d="M4 6h16M4 12h16M4 18h16"
                  ></path>
                </svg>
              </span>
            </button>
          </div>

          {/* Mobile Menu */}
          <div
            className={`
                        fixed top-0 left-0 min-h-screen w-64 bg-[#c0c0c0] shadow-lg transform transition-transform
                        duration-300 ease-in-out ${isMobileMenuOpen ? "translate-x-0" : "-translate-x-full"}
                        lg:hidden z-50
                    `}
          >
            <ul className="flex flex-col h-full gap-4 p-4">
              <li className="mt-4">
                <a href="#" className="font-medium text-zinc-950">
                  Login/Register
                </a>
              </li>
            </ul>
          </div>

          {/* Desktop Menu */}
          <div className="hidden lg:block">
            <ul className="flex flex-col gap-2 mt-2 mb-4 lg:mb-0 lg:mt-0 lg:flex-row lg:items-center lg:gap-6">
              <li>
                <a href="#" className="font-medium text-zinc-950">
                  Login/Register
                </a>
              </li>
            </ul>
          </div>
        </div>
      </nav>
    </div>
  );
}
