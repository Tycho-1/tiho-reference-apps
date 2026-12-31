<?php

namespace App\Http\Controllers;

use App\Documents\StoreDocument;
use App\Documents\UpdateDocument;
use App\Http\Requests\StoreDocumentRequest;
use App\Http\Requests\UpdateDocumentRequest;
use App\Models\Document;
use Illuminate\Http\RedirectResponse;
use Illuminate\View\View;

class DocumentPageController extends Controller
{
    public function index(): View
    {
        $documents = Document::query()->latest()->latest('id')->paginate(12);

        return view('documents.index', [
            'documents' => $documents,
        ]);
    }

    public function create(): View
    {
        return view('documents.create');
    }

    public function store(StoreDocumentRequest $request, StoreDocument $store): RedirectResponse
    {
        $document = $store($request->documentData());

        return redirect()
            ->route('documents.show', $document)
            ->with('notice', 'Document opgeslagen. De worker indexeert het op de achtergrond.');
    }

    public function show(Document $document): View
    {
        return view('documents.show', [
            'document' => $document,
        ]);
    }

    public function edit(Document $document): View
    {
        return view('documents.edit', [
            'document' => $document,
        ]);
    }

    public function update(UpdateDocumentRequest $request, Document $document, UpdateDocument $update): RedirectResponse
    {
        $update($document, $request->documentData());

        return redirect()
            ->route('documents.show', $document)
            ->with('notice', 'Document bijgewerkt. De worker indexeert het opnieuw op de achtergrond.');
    }
}
