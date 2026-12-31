<?php

namespace App\Http\Requests;

use Carbon\CarbonInterface;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Carbon;

class StoreDocumentRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    protected function prepareForValidation(): void
    {
        if ($this->input('publish_at') === '') {
            $this->merge(['publish_at' => null]);
        }
    }

    /**
     * @return array<string, mixed>
     */
    public function rules(): array
    {
        return [
            'title' => ['required', 'string', 'max:255'],
            'body' => ['required', 'string', 'max:20000'],
            'publish_at' => ['nullable', 'date'],
        ];
    }

    /**
     * The validated input, with publish_at in UTC. Eloquent stores the clock time and drops
     * the offset, so the conversion has to happen before the model sees the value.
     *
     * @return array{title?: string, body?: string, publish_at?: CarbonInterface|null}
     */
    public function documentData(): array
    {
        $data = $this->validated();

        if (isset($data['publish_at'])) {
            $data['publish_at'] = Carbon::parse($data['publish_at'], $this->inputTimezone())->utc();
        }

        return $data;
    }

    /**
     * Used only when the value has no offset. The browser field never sends one, so it means
     * desk time. The API reads such a value as UTC.
     */
    private function inputTimezone(): string
    {
        return $this->is('api/*') ? 'UTC' : config('documents.timezone');
    }
}
