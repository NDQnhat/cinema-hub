package com.ptit.movie.service;

import com.ptit.movie.dto.request.RoomRequest;
import com.ptit.movie.dto.response.RoomResponse;
import com.ptit.movie.dto.response.SoftDeletePreviewResponse;

import java.util.List;

public interface RoomService {
    List<RoomResponse> getAllRooms();
    RoomResponse getRoomById(Long id);
    RoomResponse createRoom(RoomRequest request);
    RoomResponse updateRoom(Long id, RoomRequest request);
    SoftDeletePreviewResponse previewDeleteRoom(Long id);
    void deleteRoom(Long id);
}

