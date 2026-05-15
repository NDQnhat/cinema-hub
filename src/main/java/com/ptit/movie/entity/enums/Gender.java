package com.ptit.movie.entity.enums;

public enum Gender {
    MALE("male"),
    FEMALE("female"),
    OTHER("other");

    private final String dbValue;

    Gender(String dbValue) {
        this.dbValue = dbValue;
    }

    public String getDbValue() {
        return dbValue;
    }

    public static Gender fromDbValue(String dbValue) {
        if (dbValue == null) {
            return null;
        }
        for (Gender gender : values()) {
            if (gender.dbValue.equalsIgnoreCase(dbValue)) {
                return gender;
            }
        }
        throw new IllegalArgumentException("Unknown gender value: " + dbValue);
    }
}
