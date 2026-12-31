@php
    $document = $document ?? null;
    $publishAt = old('publish_at', $document?->publish_at?->timezone(config('documents.timezone'))->format('Y-m-d\TH:i') ?? '');
@endphp

<form class="form" method="post" action="{{ $action }}">
    @csrf
    @isset($method)
        @method($method)
    @endisset

    <label>
        Titel
        <input type="text" name="title" value="{{ old('title', $document?->title ?? '') }}" maxlength="255" required>
    </label>
    @error('title') <p class="error">{{ $message }}</p> @enderror

    <label>
        Tekst
        <textarea name="body" rows="8" required>{{ old('body', $document?->body ?? '') }}</textarea>
    </label>
    @error('body') <p class="error">{{ $message }}</p> @enderror

    <label>
        Publiceren vanaf
        <input type="datetime-local" name="publish_at" value="{{ $publishAt }}">
    </label>
    <p class="hint">Leeg laten om te publiceren zodra de worker klaar is.</p>
    @error('publish_at') <p class="error">{{ $message }}</p> @enderror

    <button class="btn btn-primary" type="submit">{{ $submit }}</button>
</form>
