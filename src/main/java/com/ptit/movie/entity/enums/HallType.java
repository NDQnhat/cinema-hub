package com.ptit.movie.entity.enums;

public enum HallType {
    TWO_D("2D"),
    THREE_D("3D"),
    IMAX("IMAX"),
    FOUR_DX("4DX"),
    GOLD_CLASS("GOLD_CLASS");

    private final String dbValue;

    HallType(String dbValue) {
        this.dbValue = dbValue;
    }

    public String getDbValue() {
        return dbValue;
    }

    public static HallType fromDbValue(String dbValue) {
        if (dbValue == null) {
            return null;
        }
        for (HallType type : values()) {
            if (type.dbValue.equalsIgnoreCase(dbValue)) {
                return type;
            }
        }
        throw new IllegalArgumentException("Unknown hall type value: " + dbValue);
    }
}
