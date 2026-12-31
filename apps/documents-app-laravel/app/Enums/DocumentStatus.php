<?php

namespace App\Enums;

enum DocumentStatus: string
{
    case Received = 'received';
    case Scheduled = 'scheduled';
    case Published = 'published';
    case Archived = 'archived';
    case Failed = 'failed';
}
