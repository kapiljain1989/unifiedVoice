"use client";

import { useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useParams } from "next/navigation";
import {
  ChevronRight,
  Plus,
  Trash2,
  Loader2,
  ChevronDown,
  ChevronUp,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { Card } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import {
  useRAGFlowChunks,
  useAddChunk,
  useUpdateChunk,
  useDeleteChunks,
  useRAGFlowDatasets,
  useRAGFlowDocuments,
} from "@/hooks/use-ragflow";
import type { RAGFlowChunk } from "@/lib/api/types";

export default function ChunksPage() {
  const router = useRouter();
  const params = useParams();
  const searchParams = useSearchParams();

  const datasetId = params.dataset_id as string;
  const documentId = params.document_id as string;
  const credentialId = searchParams.get("credential_id") || "";

  const [addOpen, setAddOpen] = useState(false);
  const [editingChunkId, setEditingChunkId] = useState<string | null>(null);
  const [expandedChunkId, setExpandedChunkId] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null);
  const [newChunkContent, setNewChunkContent] = useState("");
  const [editContent, setEditContent] = useState("");
  const [editAvailable, setEditAvailable] = useState(true);

  const { data: datasets } = useRAGFlowDatasets(credentialId);
  const { data: documents } = useRAGFlowDocuments(credentialId, datasetId);
  const { data: chunks, isLoading } = useRAGFlowChunks(
    credentialId,
    datasetId,
    documentId
  );
  const addChunk = useAddChunk();
  const updateChunk = useUpdateChunk();
  const deleteChunks = useDeleteChunks();

  const dataset = datasets?.find((d) => d.id === datasetId);
  const document = documents?.find((d) => d.id === documentId);

  const handleAddChunk = () => {
    if (!newChunkContent.trim()) return;
    addChunk.mutate(
      {
        credentialId,
        datasetId,
        docId: documentId,
        content: newChunkContent.trim(),
      },
      {
        onSuccess: () => {
          setAddOpen(false);
          setNewChunkContent("");
        },
      }
    );
  };

  const handleStartEdit = (chunk: RAGFlowChunk) => {
    setEditingChunkId(chunk.id);
    setEditContent(chunk.content);
    setEditAvailable(chunk.available);
    setExpandedChunkId(null);
  };

  const handleSaveEdit = () => {
    if (!editingChunkId || !editContent.trim()) return;
    updateChunk.mutate(
      {
        credentialId,
        datasetId,
        docId: documentId,
        chunkId: editingChunkId,
        content: editContent.trim(),
        available: editAvailable,
      },
      {
        onSuccess: () => {
          setEditingChunkId(null);
          setEditContent("");
        },
      }
    );
  };

  const handleDelete = (chunkId: string) => {
    deleteChunks.mutate({
      credentialId,
      datasetId,
      docId: documentId,
      chunkIds: [chunkId],
    });
    setDeleteTarget(null);
  };

  const truncateContent = (content: string, length: number = 200) => {
    return content.length > length
      ? content.substring(0, length) + "..."
      : content;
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
        <button
          onClick={() =>
            router.push(`/knowledge/${datasetId}?credential_id=${credentialId}`)
          }
          className="hover:text-foreground"
        >
          {dataset?.name}
        </button>
        <ChevronRight className="h-4 w-4" />
        <span className="text-foreground font-medium">{document?.name}</span>
      </div>

      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Chunks</h1>
          <p className="text-sm text-muted-foreground mt-1">
            Manage chunks for this document
          </p>
        </div>
        <Button
          onClick={() => setAddOpen(true)}
          className="gap-2"
        >
          <Plus className="h-4 w-4" />
          Add Chunk
        </Button>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-24 w-full" />
          ))}
        </div>
      ) : !chunks || chunks.length === 0 ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">No chunks yet.</p>
        </Card>
      ) : (
        <div className="space-y-3">
          {chunks.map((chunk) => (
            <div key={chunk.id} className="border rounded-lg p-4">
              {editingChunkId === chunk.id ? (
                <div className="space-y-4">
                  <div className="space-y-2">
                    <Label htmlFor={`edit-content-${chunk.id}`}>
                      Content
                    </Label>
                    <Textarea
                      id={`edit-content-${chunk.id}`}
                      value={editContent}
                      onChange={(e) => setEditContent(e.target.value)}
                      rows={6}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <Switch
                      id={`available-${chunk.id}`}
                      checked={editAvailable}
                      onCheckedChange={setEditAvailable}
                    />
                    <Label htmlFor={`available-${chunk.id}`} className="mb-0">
                      Available
                    </Label>
                  </div>
                  <div className="flex gap-2 justify-end">
                    <Button
                      variant="outline"
                      onClick={() => setEditingChunkId(null)}
                    >
                      Cancel
                    </Button>
                    <Button
                      onClick={handleSaveEdit}
                      disabled={!editContent.trim() || updateChunk.isPending}
                    >
                      {updateChunk.isPending && (
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      )}
                      Save
                    </Button>
                  </div>
                </div>
              ) : (
                <>
                  <div className="space-y-3">
                    <div className="flex items-start justify-between gap-4">
                      <div className="flex-1 space-y-2">
                        <p className="text-sm text-muted-foreground">
                          {chunk.docnm_kwd}
                        </p>
                        <p className="text-sm">
                          {expandedChunkId === chunk.id
                            ? chunk.content
                            : truncateContent(chunk.content)}
                        </p>
                      </div>
                      <div className="flex gap-1">
                        {expandedChunkId === chunk.id ? (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setExpandedChunkId(null)}
                          >
                            <ChevronUp className="h-4 w-4" />
                          </Button>
                        ) : (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setExpandedChunkId(chunk.id)}
                          >
                            <ChevronDown className="h-4 w-4" />
                          </Button>
                        )}
                      </div>
                    </div>
                    <div className="flex items-center justify-between pt-2 border-t">
                      <div className="flex items-center gap-3 text-xs text-muted-foreground">
                        <span>
                          Available: {chunk.available ? "Yes" : "No"}
                        </span>
                      </div>
                      <div className="flex gap-2">
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => handleStartEdit(chunk)}
                        >
                          Edit
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => setDeleteTarget(chunk.id)}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                </>
              )}
            </div>
          ))}
        </div>
      )}

      <Dialog open={addOpen} onOpenChange={setAddOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Add Chunk</DialogTitle>
            <DialogDescription>
              Add a new chunk to this document
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="chunk-content">Content *</Label>
              <Textarea
                id="chunk-content"
                placeholder="Enter chunk content"
                value={newChunkContent}
                onChange={(e) => setNewChunkContent(e.target.value)}
                rows={6}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAddOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleAddChunk}
              disabled={!newChunkContent.trim() || addChunk.isPending}
            >
              {addChunk.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Add
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={deleteTarget !== null} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Delete Chunk</DialogTitle>
            <p className="text-sm text-muted-foreground mt-2">
              Are you sure you want to delete this chunk? This action cannot be
              undone.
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
