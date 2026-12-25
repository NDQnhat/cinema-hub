package com.ptit.movie.exception;

import com.ptit.movie.dto.response.SoftDeletePreviewResponse;
public class SoftDeleteBlockedException extends BusinessException {
    private final SoftDeletePreviewResponse preview;

    public SoftDeleteBlockedException(String message, SoftDeletePreviewResponse preview) {
        super(message);
        this.preview = preview;
    }

    public SoftDeletePreviewResponse getPreview() {
        return preview;
    }
}
