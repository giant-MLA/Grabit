package com.paymentplatform.dto;
import jakarta.validation.constraints.*;
import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.time.ZonedDateTime;

public class UpdateDeliveryDetailsRequest {
    
    @NotBlank(message = "Delivery address is required")
    @Size(max = 500, message = "Address must not exceed 500 characters")
    private String deliveryAddress;

    @NotBlank(message = "Delivery city is required")
    private String deliveryCity;

    private String deliveryPostalCode;
@NotBlank(message = "Please provide Delivery Country")
    private String deliveryCountry = "TZ";

    private String deliveryMethod = "STANDARD";
    
    @NotBlank(message = "Contact information is required")
    @Size(max = 100, message = "Contact info must not exceed 100 characters")
    private String contactInfo;

    private String contactPhone;

    private  String contactEmail;
    
    @NotNull(message = "Delivery window start is required")
    @Future(message = "Delivery window start must be in the future")
    private ZonedDateTime deliveryWindowStart;

    @NotBlank(message = "Provide delivery State")
    private String deliveryState;
    
    @NotNull(message = "Delivery window end is required")
    @Future(message = "Delivery window end must be in the future")
    private ZonedDateTime deliveryWindowEnd;
    
    @DecimalMin(value = "0.00", message = "Delivery cost cannot be negative")
    @Digits(integer = 8, fraction = 2, message = "Delivery cost format is invalid")
    private BigDecimal deliveryCost;
    
    @Size(max = 1000, message = "Delivery instructions must not exceed 1000 characters")
    private String deliveryInstructions;
    
    // Validation method
    @AssertTrue(message = "Delivery window end must be after start")
    public boolean isValidDeliveryWindow() {
        if (deliveryWindowStart == null || deliveryWindowEnd == null) {
            return true; // Let @NotNull handle null validation
        }
        return deliveryWindowEnd.isAfter(deliveryWindowStart);
    }


    
    // Constructors
    public UpdateDeliveryDetailsRequest() {}
    
    // Getters and Setters
    public String getContactInfo() { return contactInfo; }
    public void setContactInfo(String contactInfo) { this.contactInfo = contactInfo; }
    
    public ZonedDateTime getDeliveryWindowStart() { return deliveryWindowStart; }
    public void setDeliveryWindowStart(ZonedDateTime deliveryWindowStart) {
        this.deliveryWindowStart = deliveryWindowStart; 
    }
    
    public ZonedDateTime getDeliveryWindowEnd() { return deliveryWindowEnd; }
    public void setDeliveryWindowEnd(ZonedDateTime deliveryWindowEnd) {
        this.deliveryWindowEnd = deliveryWindowEnd; 
    }
    
    public BigDecimal getDeliveryCost() { return deliveryCost; }
    public void setDeliveryCost(BigDecimal deliveryCost) { this.deliveryCost = deliveryCost; }
    
    public String getDeliveryInstructions() { return deliveryInstructions; }
    public void setDeliveryInstructions(String deliveryInstructions) { 
        this.deliveryInstructions = deliveryInstructions; 
    }

    public String getDeliveryAddress() {
        return deliveryAddress;
    }

    public void setDeliveryAddress(String deliveryAddress) {
        this.deliveryAddress = deliveryAddress;
    }

    public String getDeliveryCity() {
        return deliveryCity;
    }

    public void setDeliveryCity(String deliveryCity) {
        this.deliveryCity = deliveryCity;
    }

    public String getDeliveryPostalCode() {
        return deliveryPostalCode;
    }

    public void setDeliveryPostalCode(String deliveryPostalCode) {
        this.deliveryPostalCode = deliveryPostalCode;
    }

    public String getDeliveryCountry() {
        return deliveryCountry;
    }

    public void setDeliveryCountry(String deliveryCountry) {
        this.deliveryCountry = deliveryCountry;
    }

    public String getDeliveryMethod() {
        return deliveryMethod;
    }

    public void setDeliveryMethod(String deliveryMethod) {
        this.deliveryMethod = deliveryMethod;
    }

    public String getContactPhone() {
        return contactPhone;
    }

    public void setContactPhone(String contactPhone) {
        this.contactPhone = contactPhone;
    }

    public String getContactEmail() {
        return contactEmail;
    }

    public void setContactEmail(String contactEmail) {
        this.contactEmail = contactEmail;
    }

    public String getDeliveryState() {
        return deliveryState;
    }

    public void setDeliveryState(String deliveryState) {
        this.deliveryState = deliveryState;
    }
}