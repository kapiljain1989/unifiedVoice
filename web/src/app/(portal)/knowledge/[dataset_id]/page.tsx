"use client";

import { useRef, useState, useMemo } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useParams } from "next/navigation";
import { ChevronRight, Trash2, Play, Loader2, Upload, AlertCircle, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import {
  useRAGFlowDocuments,
  useUploadDocuments,
  useDeleteDocuments,
  useStartParsing,
} from "@/hooks/use-ragflow";
import { useRAGFlowDatasets } from "@/hooks/use-ragflow";

const STATUS_COLORS: Record<string, string> = {
  UNSTART: "bg-gray-100 text-gray-800",
  RUNNING: "bg-blue-100 text-blue-800 animate-pulse",
  DONE: "bg-green-100 text-green-800",
  FAIL: "bg-red-100 text-red-800",
};

const STATUS_LABELS: Record<string, string> = {
  UNSTART: "Pending",
  RUNNING: "Parsing",
  DONE: "Done",
  FAIL: "Failed",
};

export default function DocumentsPage() {
  const router = useRouter();
  const params = useParams();
  const searchParams = useSearchParams();
  const datasetId = params.dataset_id as string;
  const credentialId = searchParams.get("credential_id") || "";

  const fileInputRef = useRef<HTMLInputElement>(null);
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null);
  const [dragging, setDragging] = useState(false);

  const { data: datasets } = useRAGFlowDatasets(credentialId);
  const [hasParsingDocs, setHasParsingDocs] = useState(false);

  const { data: documents, isLoading } = useRAGFlowDocuments(
    credentialId,
    datasetId,
    hasParsingDocs
  );

  // Update parsing status whenever documents change
  useMemo(() => {
    if (documents) {
      setHasParsingDocs(documents.some((d) => d.run === "RUNNING"));
    }
  }, [documents]);

  const uploadDocs = useUploadDocuments();
  const deleteDocs = useDeleteDocuments();
  const startParsing = useStartParsing();

  const dataset = datasets?.find((d) => d.id === datasetId);

  const failedDocs = useMemo(
    () => documents?.filter((d) => d.run === "FAIL") || [],
    [documents]
  );

  const handleRetryAllFailed = () => {
    if (failedDocs.length === 0) return;
    startParsing.mutate({
      credentialId,
      datasetId,
      docIds: failedDocs.map((d) => d.id),
    });
  };

  const handleFileSelect = (files: FileList | null) => {
    if (!files || files.length === 0) return;
    uploadDocs.mutate({
      credentialId,
      datasetId,
      files: Array.from(files),
    });
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragging(true);
  };

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragging(false);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragging(false);
    handleFileSelect(e.dataTransfer.files);
  };

  const handleParse = (docId: string) => {
    startParsing.mutate({
      credentialId,
      datasetId,
      docIds: [docId],
    });
  };

  const handleDelete = (docId: string) => {
    deleteDocs.mutate({
      credentialId,
      datasetId,
      docIds: [docId],
    });
    setDeleteTarget(null);
  };

  const handleRowClick = (docId: string) => {
    router.push(
      `/knowledge/${datasetId}/${docId}?credential_id=${credentialId}`
    );
  };

  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return "0 B";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round((bytes / Math.pow(k, i)) * 10) / 10 + " " + sizes[i];
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <button
          onClick={() => router.push("/knowledge")}
          className="hover:text-foreground"
        >
          Knowledge Bases
        </button>
        <ChevronRight className="h-4 w-4" />
        <span className="text-foreground font-medium">{dataset?.name}</span>
      </div>

      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Documents</h1>
          <p className="text-sm text-muted-foreground mt-1">
            Upload and manage documents for this knowledge base
          </p>
        </div>
        {failedDocs.length > 0 && (
          <Button
            variant="outline"
            size="sm"
            onClick={handleRetryAllFailed}
            disabled={startParsing.isPending}
            className="text-red-600 border-red-200 hover:bg-red-50"
          >
            {startParsing.isPending ? (
              <Loader2 className="h-4 w-4 animate-spin mr-2" />
            ) : (
              <RotateCcw className="h-4 w-4 mr-2" />
            )}
            Retry {failedDocs.length} Failed
          </Button>
        )}
      </div>

      <div
        className={`border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition ${
          dragging
            ? "border-primary bg-primary/5"
            : "border-muted-foreground/25 hover:border-muted-foreground/50"
        }`}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
        onClick={() => fileInputRef.current?.click()}
      >
        <input
          ref={fileInputRef}
          type="file"
          multiple
          className="hidden"
          onChange={(e) => handleFileSelect(e.target.files)}
        />
        <div className="flex flex-col items-center gap-2">
          <Upload className="h-6 w-6 text-muted-foreground" />
          <p className="text-sm font-medium">Drop files here or click to upload</p>
          <p className="text-xs text-muted-foreground">
            Support for PDF, DOCX, TXT, Excel, CSV, and other document formats
          </p>
        </div>
        {uploadDocs.isPending && (
          <div className="mt-2 flex items-center justify-center gap-2">
            <Loader2 className="h-4 w-4 animate-spin" />
            <span className="text-sm">Uploading...</span>
          </div>
        )}
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-16 w-full" />
          ))}
        </div>
      ) : !documents || documents.length === 0 ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">
            No documents yet. Upload some to get started.
          </p>
        </Card>
      ) : (
        <div className="rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead className="text-right">Size</TableHead>
                <TableHead className="text-center">Chunks</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {documents.map((doc) => (
                <TableRow
                  key={doc.id}
                  className="cursor-pointer hover:bg-muted/50"
                  onClick={() => handleRowClick(doc.id)}
                >
                  <TableCell className="font-medium">{doc.name}</TableCell>
                  <TableCell className="text-right text-sm text-muted-foreground">
                    {formatFileSize(doc.size)}
                  </TableCell>
                  <TableCell className="text-center text-sm">
                    {doc.chunk_count}
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-col gap-1">
                      <Badge className={STATUS_COLORS[doc.run] || "bg-gray-100"}>
                        {STATUS_LABELS[doc.run] || doc.run}
                        {doc.run === "RUNNING" && ` ${Math.round(doc.progress * 100)}%`}
                      </Badge>
                      {doc.run === "RUNNING" && (
                        <div className="w-full bg-gray-200 rounded-full h-1.5">
                          <div
                            className="bg-blue-500 h-1.5 rounded-full transition-all duration-500"
                            style={{ width: `${Math.round(doc.progress * 100)}%` }}
                          />
                        </div>
                      )}
                      {doc.run === "FAIL" && doc.progress_msg && (
                        <p className="text-xs text-red-600 truncate max-w-[200px]" title={doc.progress_msg}>
                          {doc.progress_msg.split("\n").filter(Boolean).pop()}
                        </p>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {formatDate(doc.create_time)}
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-2">
                      {(doc.run === "UNSTART" || doc.run === "FAIL") && (
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleParse(doc.id);
                          }}
                          disabled={startParsing.isPending}
                          title={doc.run === "FAIL" ? "Retry parsing" : "Start parsing"}
                        >
                          {startParsing.isPending ? (
                            <Loader2 className="h-4 w-4 animate-spin" />
                          ) : doc.run === "FAIL" ? (
                            <RotateCcw className="h-4 w-4" />
                          ) : (
                            <Play className="h-4 w-4" />
                          )}
                        </Button>
                      )}
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={(e) => {
                          e.stopPropagation();
                          setDeleteTarget(doc.id);
                        }}
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      <Dialog open={deleteTarget !== null} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Document</DialogTitle>
            <p className="text-sm text-muted-foreground mt-2">
              Are you sure you want to delete this document? This action cannot
              be undone.
            </p>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteTarget(null)}>
              Cancel
            </Button>
            <Button
              onClick={() => deleteTarget && handleDelete(deleteTarget)}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
