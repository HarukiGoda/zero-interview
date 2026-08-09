"use client"

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { ColumnDef } from "@tanstack/react-table"
import { Application } from "@/gen/application/v1/application_pb"
import { Evaluation } from "@/gen/evaluation/v1/evaluation_pb"
import { Badge } from "@/components/ui/badge"
import { DataTable } from "./data-table"

export type ApplicationWithEvaluation = Application & {
  evaluation?: Evaluation
}

export interface ApplicationsListProps {
  data: ApplicationWithEvaluation[]
}

export default function ApplicationsList({ data }: ApplicationsListProps) {
  const columns: ColumnDef<ApplicationWithEvaluation>[] = [
    {
      accessorKey: "name",
      header: "名前",
    },
    {
      accessorKey: "email",
      header: "メールアドレス",
    },
    {
      accessorKey: "status",
      header: "ステータス",
      cell: ({ row }) => {
        const status = row.original.status
        return <Badge variant="outline">{status}</Badge>
      },
    },
    {
      id: "score",
      header: "AIスコア",
      cell: ({ row }) => {
        const evaluation = row.original.evaluation
        if (!evaluation) return <span className="text-muted-foreground">-</span>

        const score = evaluation.score
        const colorClass =
          score >= 80
            ? "text-emerald-600 font-bold"
            : score >= 70
              ? "text-amber-600 font-bold"
              : "text-rose-600 font-bold"

        return <span className={colorClass}>{score} / 100</span>
      },
    },
    {
      accessorKey: "createdAt",
      header: "応募日時",
      cell: ({ row }) => {
        const timestamp = row.original.createdAt
        if (!timestamp) return "-"

        const date = new Date(timestamp.nanos)
        return date.toLocaleDateString("ja-JP", {
          year: "numeric",
          month: "2-digit",
          day: "2-digit",
        })
      },
    },
  ]

  return (
    <Card>
      <CardHeader>
        <CardTitle>直近の応募者 & AI評価</CardTitle>
      </CardHeader>
      <CardContent>
        <DataTable columns={columns} data={data} />
      </CardContent>
    </Card>
  )
}
