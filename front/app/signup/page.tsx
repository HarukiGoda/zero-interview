"use client"

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion"
import { Button } from "@/components/ui/button"
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { UserService } from "@/gen/user/v1/user_pb"
import { useMutation } from "@connectrpc/connect-query"
import { Check } from "lucide-react"
import { useRouter } from "next/navigation"
import { useState } from "react"

const features = [
  {
    title: "書類選考の自動化",
    description:
      "時間がかかる書類選考作業を自動化し、採用担当者の負担を軽減します。",
  },
  {
    title: "応募者への即時レスポンス",
    description:
      "応募者へ即時にレスポンスを返し、日程調整をすることで他社に人材を取られるのを防ぎます。",
  },
]

export default function Page() {
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const router = useRouter()

  const {
    mutate: signup,
    isPending,
    error,
  } = useMutation(UserService.method.register)

  const handleSubmit = (e: React.SubmitEvent) => {
    e.preventDefault()
    signup(
      { email, password },
      {
        onSuccess: (data) => {
          console.log("Registered successfully", data)
          router.push("/login")
        },
        onError: (error) => {
          console.error("Failed to register", error)
        },
      }
    )
  }

  return (
    <main className="grid min-h-screen w-full lg:grid-cols-2">
      {/* 左側：ブランド・特徴セクション */}
      <div className="flex flex-col justify-between bg-foreground p-8 text-background lg:p-16">
        <div className="space-y-6">
          <div className="space-y-2">
            <h1 className="text-3xl font-bold tracking-tight">
              アカウントを作成する
            </h1>
            <h3 className="text-sm text-zinc-400">
              zero-interviewを使って採用を効率化しましょう
            </h3>
          </div>

          <Accordion className="w-full max-w-lg">
            <AccordionItem value="desc" className="border-zinc-800">
              <AccordionTrigger className="text-sm font-medium hover:no-underline">
                zero-interviewの特徴
              </AccordionTrigger>
              <AccordionContent className="pt-2">
                <ul className="space-y-4">
                  {features.map((feature) => (
                    <li key={feature.title} className="flex items-start gap-3">
                      <Check className="mt-1 h-4 w-4 shrink-0 text-background" />
                      <div>
                        <span className="mb-0.5 block text-sm font-bold">
                          {feature.title}
                        </span>
                        <p className="text-xs leading-relaxed text-zinc-400">
                          {feature.description}
                        </p>
                      </div>
                    </li>
                  ))}
                </ul>
              </AccordionContent>
            </AccordionItem>
          </Accordion>
        </div>

        <div className="pt-8 text-xs text-zinc-500">
          © zero-interview Inc. All rights reserved.
        </div>
      </div>

      {/* 右側：フォームセクション */}
      <div className="flex items-center justify-center bg-background p-8 lg:p-16">
        <div className="w-full max-w-md">
          <form onSubmit={handleSubmit}>
            <FieldGroup>
              <FieldSet className="space-y-6">
                <div>
                  <FieldLegend className="text-2xl font-bold tracking-tight">
                    Sign up
                  </FieldLegend>
                  <p className="mt-1 text-sm text-muted-foreground">
                    必要事項を入力してアカウントを作成してください
                  </p>
                </div>

                <FieldGroup className="space-y-4">
                  <Field>
                    <FieldLabel htmlFor="email">Email</FieldLabel>
                    <Input
                      id="email"
                      type="email"
                      placeholder="Email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      required
                    />
                  </Field>
                  <Field>
                    <FieldLabel htmlFor="password">Password</FieldLabel>
                    <Input
                      id="password"
                      type="password"
                      placeholder="Password"
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      required
                    />
                    <span className="text-destructive">{error?.message}</span>
                  </Field>
                  <Field className="pt-2">
                    <Button
                      type="submit"
                      size="lg"
                      className="w-full font-semibold"
                      disabled={isPending}
                    >
                      <span>{isPending ? "Creating..." : "Sign up"}</span>
                    </Button>
                  </Field>
                </FieldGroup>
              </FieldSet>
            </FieldGroup>
          </form>
        </div>
      </div>
    </main>
  )
}
