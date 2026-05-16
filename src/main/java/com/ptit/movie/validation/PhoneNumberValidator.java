package com.ptit.movie.validation;

import jakarta.validation.ConstraintValidator;
import jakarta.validation.ConstraintValidatorContext;

public class PhoneNumberValidator implements ConstraintValidator<ValidPhoneNumber, String> {

    @Override
    public boolean isValid(String phone, ConstraintValidatorContext context) {
        if (phone == null) {
            return true; // Optional field, use @NotNull if required
        }
        return phone.matches("^(0|\\+84)[3|5|7|8|9]\\d{8}$");
    }
}
