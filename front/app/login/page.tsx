"use client"

import { Button, buttonVariants } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { AuthService } from "@/gen/auth/v1/auth_pb"
import { useMutation } from "@connectrpc/connect-query"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState } from "react"
import Background from "../../public/background.jpg"
import Image from "next/image"
import { Separator } from "@/components/ui/separator"
import GoogleIcon from "@/components/logo/google-icon"

export default function Page() {
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const router = useRouter()

  const { mutate, isPending, error } = useMutation(AuthService.method.login)

  const handleSubmit = (e: React.SubmitEvent<HTMLFormElement>) => {
    e.preventDefault()
    mutate(
      { email, password },
      {
        onSuccess: (data) => {
          console.log("Login success:", data)
          router.push("/dashboard")
        },
        onError: (err) => {
          console.error("Login failed:", err)
        },
      }
    )
  }

  return (
    <main className="flex min-h-screen w-full flex-col items-center justify-center p-4">
      <Image
        src={Background}
        alt="Background"
        className="absolute inset-0 -z-10 h-full w-full object-cover"
        priority
      />
      <Card className="mx-auto my-auto h-full w-full max-w-lg border-border shadow-2xl backdrop-blur-md lg:px-16 lg:py-8">
        <CardHeader>
          <CardTitle className="text-xl font-bold tracking-tight">
            Sign in to zero-interview
          </CardTitle>
          <CardAction>
            <Link
              className={buttonVariants({
                variant: "link",
              })}
              href="/signup"
            >
              Sign up
            </Link>
          </CardAction>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} id="login-form">
            <div className="flex flex-col gap-6">
              <div className="grid gap-2">
                <Label htmlFor="email">Email</Label>
                <Input
                  type="email"
                  id="email"
                  name="email"
                  placeholder="Email"
                  autoComplete="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-2">
                <div className="flex items-center">
                  <Label htmlFor="password">Password</Label>
                  <Link
                    href="#"
                    className={buttonVariants({
                      variant: "link",
                      className: "ml-auto h-auto p-0 text-xs",
                    })}
                  >
                    Forgot your password?
                  </Link>
                </div>
                <Input
                  id="password"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  placeholder="Password"
                  required
                />
              </div>
            </div>
            {error && (
              <p className="mt-4 rounded-md border border-destructive/20 bg-destructive/10 p-2.5 text-sm text-destructive">
                {error.message}
              </p>
            )}
            <Button
              type="submit"
              form="login-form"
              className="mt-8 w-full font-semibold"
              disabled={isPending}
            >
              {isPending ? "Signing in..." : "Login"}
            </Button>
          </form>

          <div className="relative my-4">
            <div className="absolute inset-0 flex items-center">
              <Separator className="w-full" />
            </div>
            <div className="relative mx-auto flex w-fit justify-center bg-card text-xs">
              <span className="px-2">or</span>
            </div>
          </div>
          <Button variant="secondary" className="w-full" disabled>
            <GoogleIcon className="mr-2 h-4 w-4" />
            Continue with Google
          </Button>
        </CardContent>
      </Card>
    </main>
  )
}
