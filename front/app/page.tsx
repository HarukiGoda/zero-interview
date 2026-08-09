import Link from "next/link"
import { buttonVariants } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { CheckCircle2, Zap, DollarSign, Clock, ArrowRight } from "lucide-react"
import { cn } from "@/lib/utils"
import heroImage from "@/public/hero.svg"
import Image from "next/image"
import { ThemeProvider } from "@/components/theme-provider"

export default function LandingPage() {
  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        {/* ヘッダー */}
        <header className="sticky top-0 z-50 flex h-16 items-center justify-between border-b bg-background/80 px-6 backdrop-blur-md md:px-12">
          <div className="flex items-center gap-2 text-xl font-bold tracking-tight">
            <span className="rounded-lg bg-primary px-2 py-1 text-primary-foreground">
              0
            </span>
            <span>zero-interview</span>
          </div>
          <nav className="hidden gap-6 text-sm font-medium text-muted-foreground md:flex">
            <a href="#features" className="transition hover:text-foreground">
              特徴
            </a>
            <a
              href="#how-it-works"
              className="transition hover:text-foreground"
            >
              導入の流れ
            </a>
            <a href="#pricing" className="transition hover:text-foreground">
              料金
            </a>
          </nav>
          <div className="flex items-center gap-4">
            <Link href="/login" className="text-sm font-medium hover:underline">
              ログイン
            </Link>
            <Link
              href="/signup"
              className={cn(buttonVariants(), "gap-2 text-base")}
            >
              無料ではじめる <ArrowRight className="h-4 w-4" />
            </Link>
          </div>
        </header>

        <main className="flex-1">
          {/* ファーストビュー */}
          <section className="relative overflow-hidden py-12 md:py-20">
            <div className="container mx-auto grid grid-cols-1 items-center gap-12 px-4 md:px-12 lg:grid-cols-2">
              {/* 左側：テキストエリア */}
              <div className="flex flex-col space-y-6 text-left">
                <div className="mx-auto inline-flex items-center gap-2 rounded-full bg-muted px-4 py-1.5 text-sm font-medium text-muted-foreground lg:mx-0">
                  <Zap className="h-4 w-4 text-primary" />
                  <span>応募から秒速の自動スクリーニング</span>
                </div>

                <h1 className="text-center text-4xl font-extrabold tracking-tight sm:text-5xl md:text-6xl lg:text-left lg:text-6xl">
                  面接、AIに全部 <br />
                  <span className="text-primary">おまかせ</span>
                  <br className="hidden lg:block" />
                  しませんか？
                </h1>

                <p className="mx-auto max-w-xl text-center text-lg text-muted-foreground sm:text-xl lg:mx-0 lg:text-left">
                  応募直後の「秒速対応」で他社への離脱を阻止。
                  書類選考から日程調整まで、忙しい店長の時間は1秒も奪わせない。
                </p>

                <div className="mx-auto flex flex-col gap-4 sm:flex-row lg:mx-0">
                  <Link
                    href="/signup"
                    className={cn(
                      buttonVariants({ size: "lg" }),
                      "gap-2 text-base"
                    )}
                  >
                    無料でデモを試す <ArrowRight className="h-4 w-4" />
                  </Link>
                  <Link
                    href="#pricing"
                    className={cn(
                      buttonVariants({ size: "lg", variant: "outline" }),
                      "gap-2 text-base"
                    )}
                  >
                    料金プランを見る
                  </Link>
                </div>
              </div>

              {/* 右側：ヒーローイメージ */}
              <div className="w-full">
                <div className="overflow-hidden rounded-xl border bg-card p-2 shadow-sm">
                  <div className="flex flex-col items-center justify-center rounded-lg p-2 text-center">
                    <Image
                      src={heroImage}
                      alt="AI面接代行のイメージ"
                      priority
                      className="h-auto w-full"
                    />
                  </div>
                </div>
              </div>
            </div>
          </section>

          {/* 課題提起 */}
          <section
            id="pain-points"
            className="border-t bg-muted/40 py-20 md:py-28"
          >
            <div className="container mx-auto px-6 md:px-12">
              <div className="mb-16 space-y-4 text-center">
                <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
                  採用活動、こんなストレスを抱えていませんか？
                </h2>
                <p className="text-muted-foreground">
                  日々の店舗運営で手一杯なあなたへ
                </p>
              </div>
              <div className="grid grid-cols-1 gap-8 md:grid-cols-3">
                <Card className="bg-background">
                  <CardHeader>
                    <CardTitle className="text-xl">
                      ⚡ 対応が遅れて逃げられる
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-muted-foreground">
                    応募があってから連絡するまでの数時間のタイムロスが原因で、他のアルバイトに先を越されてしまう。
                  </CardContent>
                </Card>
                <Card className="bg-background">
                  <CardHeader>
                    <CardTitle className="text-xl">
                      💨 ドタキャンが多すぎる
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-muted-foreground">
                    シフトを調整して万全の態勢で待っていたのに、連絡なしで現れない。時間の無駄に…。
                  </CardContent>
                </Card>
                <Card className="bg-background">
                  <CardHeader>
                    <CardTitle className="text-xl">
                      📄 履歴書を見る暇がない
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-muted-foreground">
                    大量の応募者の履歴書に目を通し、一人ずつ日程調整の連絡をする余裕がそもそもない。
                  </CardContent>
                </Card>
              </div>
            </div>
          </section>

          {/* 特徴・選ばれる理由 */}
          <section id="features" className="py-20 md:py-28">
            <div className="container mx-auto px-6 md:px-12">
              <div className="mb-16 space-y-4 text-center">
                <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
                  zero-interviewが選ばれる3つの理由
                </h2>
                <p className="text-muted-foreground">
                  テクノロジーの力で、採用業務を極限までスマートに
                </p>
              </div>
              <div className="grid grid-cols-1 gap-12 lg:grid-cols-3">
                <div className="space-y-4">
                  <div className="inline-flex h-12 w-12 items-center justify-center rounded-lg bg-primary/10 text-primary">
                    <Clock className="h-6 w-6" />
                  </div>
                  <h3 className="text-xl font-bold">
                    1. 応募から秒速の自動スクリーニング
                  </h3>
                  <p className="leading-relaxed text-muted-foreground">
                    応募データを受け取った瞬間にAIが条件を自動判定。待たせる暇を与えず、優秀な人材を最速でキープします。
                  </p>
                </div>
                <div className="space-y-4">
                  <div className="inline-flex h-12 w-12 items-center justify-center rounded-lg bg-primary/10 text-primary">
                    <Zap className="h-6 w-6" />
                  </div>
                  <h3 className="text-xl font-bold">
                    2. Gemini AIによる賢い適性チェック
                  </h3>
                  <p className="leading-relaxed text-muted-foreground">
                    最新のAIが志望動機やシフト希望を瞬時にスコアリング。本当に会うべき候補者だけを店長にお届けします。
                  </p>
                </div>
                <div className="space-y-4">
                  <div className="inline-flex h-12 w-12 items-center justify-center rounded-lg bg-primary/10 text-primary">
                    <DollarSign className="h-6 w-6" />
                  </div>
                  <h3 className="text-xl font-bold">
                    3. 圧倒的な低コスト（1件1,000円〜）
                  </h3>
                  <p className="leading-relaxed text-muted-foreground">
                    高額な求人広告や紹介会社とはおさらば。面接が成立した分だけの、無駄のない完全成果報酬に近いモデル。
                  </p>
                </div>
              </div>
            </div>
          </section>

          {/* 料金プラン */}
          <section id="pricing" className="border-t bg-muted/40 py-20 md:py-28">
            <div className="container mx-auto px-6 md:px-12">
              <div className="mb-16 space-y-4 text-center">
                <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
                  シンプルな料金プラン
                </h2>
                <p className="text-muted-foreground">
                  リスクゼロで始められる透明性の高い価格設定
                </p>
              </div>
              <div className="mx-auto max-w-md">
                <Card className="border-2 border-primary bg-background shadow-lg">
                  <CardHeader className="pt-8 pb-8 text-center">
                    <CardTitle className="text-2xl font-bold">
                      従量課金プラン
                    </CardTitle>
                    <CardDescription>
                      店舗の採用コストを劇的に最適化
                    </CardDescription>
                    <div className="mt-6 flex items-baseline justify-center gap-1">
                      <span className="text-5xl font-extrabold tracking-tight">
                        ¥1,000
                      </span>
                      <span className="text-muted-foreground">/ 面接成立</span>
                    </div>
                  </CardHeader>
                  <CardContent className="space-y-4 pb-8">
                    <div className="space-y-3 text-sm">
                      <div className="flex items-center gap-3">
                        <CheckCircle2 className="h-5 w-5 shrink-0 text-primary" />
                        <span>初期費用・月額基本料 0円</span>
                      </div>
                      <div className="flex items-center gap-3">
                        <CheckCircle2 className="h-5 w-5 shrink-0 text-primary" />
                        <span>秒速AI自動スクリーニング使い放題</span>
                      </div>
                      <div className="flex items-center gap-3">
                        <CheckCircle2 className="h-5 w-5 shrink-0 text-primary" />
                        <span>自動面接日程調整機能</span>
                      </div>
                      <div className="flex items-center gap-3">
                        <CheckCircle2 className="h-5 w-5 shrink-0 text-primary" />
                        <span>リアルタイムダッシュボード利用</span>
                      </div>
                    </div>
                    <div className="flex w-full pt-6">
                      <Link
                        href="/signup"
                        className={cn(
                          buttonVariants({ size: "lg" }),
                          "mx-auto gap-2 text-base"
                        )}
                      >
                        無料で今すぐはじめる <ArrowRight className="h-4 w-4" />
                      </Link>
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          </section>

          {/* フッター前CTA */}
          <section className="py-20 md:py-28">
            <div className="container mx-auto px-6 text-center md:px-12">
              <div className="mx-auto max-w-2xl space-y-6">
                <h2 className="text-3xl font-bold tracking-tight sm:text-4xl">
                  採用のムダをゼロにして、
                  <br />
                  店長の本来の仕事を取り戻そう
                </h2>
                <p className="text-muted-foreground">
                  アカウント作成はたったの3分。今すぐ自動化を体験してください。
                </p>
                <div>
                  <Link
                    href="/signup"
                    className={cn(
                      buttonVariants({ size: "lg" }),
                      "mx-auto gap-2 text-base"
                    )}
                  >
                    無料で今すぐはじめる <ArrowRight className="h-4 w-4" />
                  </Link>
                </div>
              </div>
            </div>
          </section>
        </main>

        {/* フッター */}
        <footer className="border-t py-8 text-center text-sm text-muted-foreground">
          <div className="container mx-auto px-6">
            <p>&copy; 2026 zero-interview Inc. All rights reserved.</p>
          </div>
        </footer>
      </div>
    </ThemeProvider>
  )
}
