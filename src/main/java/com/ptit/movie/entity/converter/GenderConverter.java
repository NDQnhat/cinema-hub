package com.ptit.movie.entity.converter;

import com.ptit.movie.entity.enums.Gender;
import jakarta.persistence.AttributeConverter;
import jakarta.persistence.Converter;

@Converter(autoApply = false)
public class GenderConverter implements AttributeConverter<Gender, String> {

    @Override
    public String convertToDatabaseColumn(Gender attribute) {
        return attribute == null ? null : attribute.getDbValue();
    }

    @Override
    public Gender convertToEntityAttribute(String dbData) {
        return Gender.fromDbValue(dbData);
    }
}

