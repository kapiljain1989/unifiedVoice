"use client";

import { useState } from "react";
import { MessageSquare, Plus, Edit2, Trash2, Loader2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Card } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  useCredentials,
} from "@/hooks/use-agent-credentials";
import {
  useRAGFlowChats,
  useCreateChat,
  useUpdateChat,
  useDeleteChats,
  useRAGFlowDatasets,
} from "@/hooks/use-ragflow";
import type {
  RAGFlowChatAssistant,
  CreateRAGFlowChatRequest,
  UpdateRAGFlowChatRequest,
} from "@/lib/api/types";

export default function ChatsPage() {
  const { data: credentialsData } = useCredentials();
  const [selectedCredentialId, setSelectedCredentialId] = useState<string>("");
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [editingChat, setEditingChat] = useState<RAGFlowChatAssistant | null>(
    null
  );
  const [formData, setFormData] = useState<
    CreateRAGFlowChatRequest & { name: string }
  >({
    name: "",
    dataset_ids: [],
  });
  const [datasetInput, setDatasetInput] = useState("");

  const { data: chatsData, isLoading } = useRAGFlowChats(selectedCredentialId);
  const { data: datasetsData } = useRAGFlowDatasets(selectedCredentialId);
  const createChat = useCreateChat();
  const updateChat = useUpdateChat();
  const deleteChats = useDeleteChats();

  const ragflowCredentials =
    credentialsData?.filter((c) => c.credential_type === "ragflow") || [];

  const handleCreateOpen = () => {
    setFormData({
      name: "",
      dataset_ids: [],
    });
    setDatasetInput("");
    setCreateOpen(true);
  };

  const handleEditOpen = (chat: RAGFlowChatAssistant) => {
    setEditingChat(chat);
    setFormData({
      name: chat.name,
      dataset_ids: chat.dataset_ids,
    });
    setDatasetInput("");
    setEditOpen(true);
  };

  const handleAddDataset = (datasetId: string | null) => {
    if (!datasetId || formData.dataset_ids.includes(datasetId)) return;
    setFormData((prev) => ({
      ...prev,
      dataset_ids: [...prev.dataset_ids, datasetId],
    }));
  };

  const handleRemoveDataset = (datasetId: string) => {
    setFormData((prev) => ({
      ...prev,
      dataset_ids: prev.dataset_ids.filter((id) => id !== datasetId),
    }));
  };

  const handleCreate = () => {
    if (!selectedCredentialId || !formData.name.trim()) return;

    const req: CreateRAGFlowChatRequest = {
      name: formData.name.trim(),
      dataset_ids: formData.dataset_ids,
    };

    createChat.mutate(
      { credentialId: selectedCredentialId, ...req },
      {
        onSuccess: () => {
          setCreateOpen(false);
          setFormData({
            name: "",
            dataset_ids: [],
          });
        },
      }
    );
  };

  const handleUpdate = () => {
    if (!selectedCredentialId || !editingChat || !formData.name.trim())
      return;

    const req: UpdateRAGFlowChatRequest = {
      name: formData.name.trim(),
      dataset_ids: formData.dataset_ids,
    };

    updateChat.mutate(
      {
        credentialId: selectedCredentialId,
        chatId: editingChat.id,
        ...req,
      },
      {
        onSuccess: () => {
          setEditOpen(false);
          setEditingChat(null);
        },
      }
    );
  };

  const handleDelete = (chat: RAGFlowChatAssistant) => {
    if (!selectedCredentialId) return;
    deleteChats.mutate({
      credentialId: selectedCredentialId,
      ids: [chat.id],
    });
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
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight flex items-center gap-2">
            <MessageSquare className="h-6 w-6" />
            Chat Assistants
          </h1>
          <p className="text-sm text-muted-foreground mt-1">
            Create and manage RAGFlow chat assistants
          </p>
        </div>
        <Button
          onClick={handleCreateOpen}
          disabled={!selectedCredentialId}
          className="gap-2"
        >
          <Plus className="h-4 w-4" />
          New Chat Assistant
        </Button>
      </div>

      <Card className="p-4">
        <div className="space-y-2">
          <Label htmlFor="credential-select">RAGFlow Credential</Label>
          {ragflowCredentials.length === 0 ? (
            <div className="text-sm text-muted-foreground p-3 bg-muted/50 rounded-md">
              No RAGFlow credentials found. Create one in{" "}
              <a
                href="/settings/credentials"
                className="underline text-primary hover:text-primary/80"
              >
                Settings &gt; Credentials
              </a>
              .
            </div>
          ) : (
            <Select value={selectedCredentialId || ""} onValueChange={(val) => setSelectedCredentialId(val || "")}>
              <SelectTrigger id="credential-select">
                <SelectValue placeholder="Select a credential" />
              </SelectTrigger>
              <SelectContent>
                {ragflowCredentials.map((cred) => (
                  <SelectItem key={cred.credential_id} value={cred.credential_id}>
                    {cred.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        </div>
      </Card>

      {!selectedCredentialId ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">
            Select a RAGFlow credential above to view chat assistants
          </p>
        </Card>
      ) : isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-16 w-full" />
          ))}
        </div>
      ) : !chatsData || chatsData.length === 0 ? (
        <Card className="p-8 text-center">
          <p className="text-muted-foreground">
            No chat assistants yet. Create one to get started.
          </p>
        </Card>
      ) : (
        <div className="rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Knowledge Bases</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {chatsData.map((chat) => (
                <TableRow key={chat.id} className="hover:bg-muted/50">
                  <TableCell className="font-medium">{chat.name}</TableCell>
                  <TableCell>
                    <div className="flex flex-wrap gap-1">
                      {chat.dataset_ids.length === 0 ? (
                        <span className="text-sm text-muted-foreground">-</span>
                      ) : (
                        chat.dataset_ids.map((datasetId) => {
                          const dataset = datasetsData?.find(
                            (d) => d.id === datasetId
                          );
                          return (
                            <Badge key={datasetId} variant="secondary">
                              {dataset?.name || datasetId}
                            </Badge>
                          );
                        })
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {formatDate(chat.create_time)}
                  </TableCell>
                  <TableCell className="text-right">
                    <div className="flex items-center justify-end gap-2">
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => handleEditOpen(chat)}
                      >
                        <Edit2 className="h-4 w-4" />
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => handleDelete(chat)}
                        disabled={deleteChats.isPending}
                      >
                        {deleteChats.isPending ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4" />
                        )}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Create Chat Assistant</DialogTitle>
            <DialogDescription>
              Create a new RAGFlow chat assistant
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name *</Label>
              <Input
                id="name"
                placeholder="e.g. Product Support Bot"
                value={formData.name}
                onChange={(e) =>
                  setFormData((prev) => ({ ...prev, name: e.target.value }))
                }
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="dataset-select">Link Knowledge Bases</Label>
              <div className="flex gap-2">
                <Select
                  value={datasetInput}
                  onValueChange={(value) => {
                    handleAddDataset(value);
                    setDatasetInput("");
                  }}
                >
                  <SelectTrigger id="dataset-select" className="flex-1">
                    <SelectValue placeholder="Select a knowledge base" />
                  </SelectTrigger>
                  <SelectContent>
                    {datasetsData?.map((dataset) => (
                      <SelectItem
                        key={dataset.id}
                        value={dataset.id}
                        disabled={formData.dataset_ids.includes(dataset.id)}
                      >
                        {dataset.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              {formData.dataset_ids.length > 0 && (
                <div className="flex flex-wrap gap-2 mt-3">
                  {formData.dataset_ids.map((datasetId) => {
                    const dataset = datasetsData?.find((d) => d.id === datasetId);
                    return (
                      <Badge
                        key={datasetId}
                        variant="secondary"
                        className="cursor-pointer hover:opacity-75"
                        onClick={() => handleRemoveDataset(datasetId)}
                      >
                        {dataset?.name || datasetId}
                        <span className="ml-1">×</span>
                      </Badge>
                    );
                  })}
                </div>
              )}
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleCreate}
              disabled={!formData.name.trim() || createChat.isPending}
            >
              {createChat.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Edit Chat Assistant</DialogTitle>
            <DialogDescription>
              Update the details of your chat assistant
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="edit-name">Name *</Label>
              <Input
                id="edit-name"
                placeholder="e.g. Product Support Bot"
                value={formData.name}
                onChange={(e) =>
                  setFormData((prev) => ({ ...prev, name: e.target.value }))
                }
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="edit-dataset-select">Link Knowledge Bases</Label>
              <div className="flex gap-2">
                <Select
                  value={datasetInput}
                  onValueChange={(value) => {
                    handleAddDataset(value);
                    setDatasetInput("");
                  }}
                >
                  <SelectTrigger id="edit-dataset-select" className="flex-1">
                    <SelectValue placeholder="Select a knowledge base" />
                  </SelectTrigger>
                  <SelectContent>
                    {datasetsData?.map((dataset) => (
                      <SelectItem
                        key={dataset.id}
                        value={dataset.id}
                        disabled={formData.dataset_ids.includes(dataset.id)}
                      >
                        {dataset.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              {formData.dataset_ids.length > 0 && (
                <div className="flex flex-wrap gap-2 mt-3">
                  {formData.dataset_ids.map((datasetId) => {
                    const dataset = datasetsData?.find((d) => d.id === datasetId);
                    return (
                      <Badge
                        key={datasetId}
                        variant="secondary"
                        className="cursor-pointer hover:opacity-75"
                        onClick={() => handleRemoveDataset(datasetId)}
                      >
                        {dataset?.name || datasetId}
                        <span className="ml-1">×</span>
                      </Badge>
                    );
                  })}
                </div>
              )}
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={handleUpdate}
              disabled={!formData.name.trim() || updateChat.isPending}
            >
              {updateChat.isPending && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Save
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
