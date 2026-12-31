<?php

use App\Http\Controllers\DocumentPageController;
use App\Http\Controllers\HomeController;
use Illuminate\Support\Facades\Route;

Route::get('/', HomeController::class)->name('home');

Route::get('/documenten', [DocumentPageController::class, 'index'])->name('documents.index');
Route::get('/documenten/nieuw', [DocumentPageController::class, 'create'])->name('documents.create');
Route::post('/documenten', [DocumentPageController::class, 'store'])->name('documents.store');
Route::get('/documenten/{document}/bewerken', [DocumentPageController::class, 'edit'])->name('documents.edit');
Route::put('/documenten/{document}', [DocumentPageController::class, 'update'])->name('documents.update');
Route::get('/documenten/{document}', [DocumentPageController::class, 'show'])->name('documents.show');
