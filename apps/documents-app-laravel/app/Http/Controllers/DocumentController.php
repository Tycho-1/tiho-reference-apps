<?php

namespace App\Http\Controllers;

use App\Documents\StoreDocument;
use App\Documents\UpdateDocument;
use App\Enums\DocumentStatus;
use App\Http\Requests\StoreDocumentRequest;
use App\Http\Requests\UpdateDocumentRequest;
use App\Http\Resources\DocumentResource;
use App\Models\Document;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Validation\Rule;

class DocumentController extends Controller
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $filters = $request->validate([
            'status' => ['sometimes', 'string', Rule::enum(DocumentStatus::class)],
        ]);

        $documents = Document::query()
            ->when(
                isset($filters['status']),
                fn ($query) => $query->where('status', $filters['status']),
            )
            ->latest()
            ->paginate(15);

        return DocumentResource::collection($documents);
    }

    public function store(StoreDocumentRequest $request, StoreDocument $store): JsonResponse
    {
        $document = $store($request->validated());

        return DocumentResource::make($document->fresh())
            ->response()
            ->setStatusCode(201);
    }

    public function show(Document $document): DocumentResource
    {
        return DocumentResource::make($document);
    }

    public function update(UpdateDocumentRequest $request, Document $document, UpdateDocument $update): DocumentResource
    {
        $update($document, $request->validated());

        return DocumentResource::make($document->fresh());
    }
}
