package com.ptit.movie.entity.converter;

import com.ptit.movie.entity.enums.HallType;
import jakarta.persistence.AttributeConverter;
import jakarta.persistence.Converter;

@Converter(autoApply = false)
public class HallTypeConverter implements AttributeConverter<HallType, String> {

    @Override
    public String convertToDatabaseColumn(HallType attribute) {
        return attribute == null ? null : attribute.getDbValue();
    }

    @Override
    public HallType convertToEntityAttribute(String dbData) {
        return HallType.fromDbValue(dbData);
    }
}

