<?php

namespace App\Http\Requests;

class UpdateDocumentRequest extends StoreDocumentRequest
{
    /**
     * PUT replaces the document, so it needs every required field. PATCH changes only what it sends.
     *
     * @return array<string, mixed>
     */
    public function rules(): array
    {
        if (! $this->isMethod('PATCH')) {
            return parent::rules();
        }

        return array_map(fn (array $rules) => ['sometimes', ...$rules], parent::rules());
    }

    public function documentData(): array
    {
        $data = parent::documentData();

        return $this->isMethod('PATCH') ? $data : ['publish_at' => null, ...$data];
    }
}
