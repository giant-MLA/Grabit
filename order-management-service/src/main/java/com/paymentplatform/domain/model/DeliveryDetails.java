package com.paymentplatform.domain.model;

import java.math.BigDecimal;
import java.time.ZonedDateTime;

public class DeliveryDetails {

    private String deliveryAddress;
    private String deliveryCity;
    private String deliveryState;
    private String deliveryPostalCode;
    private String deliveryCountry;
    private String contactInfo;
    private String contactPhone;
    private String contactEmail;
    private ZonedDateTime deliveryWindowStart;
    private ZonedDateTime deliveryWindowEnd;
    private BigDecimal deliveryCost;
    private String deliveryInstructions;
    private String deliveryMethod;

    public DeliveryDetails() {
    }

    public DeliveryDetails(String deliveryAddress, String deliveryCity, String deliveryState,
                           String deliveryPostalCode, String deliveryCountry, String contactInfo,
                           String contactPhone, String contactEmail, ZonedDateTime deliveryWindowStart,
                           ZonedDateTime deliveryWindowEnd, BigDecimal deliveryCost,
                           String deliveryInstructions, String deliveryMethod) {
        this.deliveryAddress = deliveryAddress;
        this.deliveryCity = deliveryCity;
        this.deliveryState = deliveryState;
        this.deliveryPostalCode = deliveryPostalCode;
        this.deliveryCountry = deliveryCountry;
        this.contactInfo = contactInfo;
        this.contactPhone = contactPhone;
        this.contactEmail = contactEmail;
        this.deliveryWindowStart = deliveryWindowStart;
        this.deliveryWindowEnd = deliveryWindowEnd;
        this.deliveryCost = deliveryCost;
        this.deliveryInstructions = deliveryInstructions;
        this.deliveryMethod = deliveryMethod;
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

    public String getDeliveryState() {
        return deliveryState;
    }

    public void setDeliveryState(String deliveryState) {
        this.deliveryState = deliveryState;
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

    public String getContactInfo() {
        return contactInfo;
    }

    public void setContactInfo(String contactInfo) {
        this.contactInfo = contactInfo;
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

    public ZonedDateTime getDeliveryWindowStart() {
        return deliveryWindowStart;
    }

    public void setDeliveryWindowStart(ZonedDateTime deliveryWindowStart) {
        this.deliveryWindowStart = deliveryWindowStart;
    }

    public ZonedDateTime getDeliveryWindowEnd() {
        return deliveryWindowEnd;
    }

    public void setDeliveryWindowEnd(ZonedDateTime deliveryWindowEnd) {
        this.deliveryWindowEnd = deliveryWindowEnd;
    }

    public BigDecimal getDeliveryCost() {
        return deliveryCost;
    }

    public void setDeliveryCost(BigDecimal deliveryCost) {
        this.deliveryCost = deliveryCost;
    }

    public String getDeliveryInstructions() {
        return deliveryInstructions;
    }

    public void setDeliveryInstructions(String deliveryInstructions) {
        this.deliveryInstructions = deliveryInstructions;
    }

    public String getDeliveryMethod() {
        return deliveryMethod;
    }

    public void setDeliveryMethod(String deliveryMethod) {
        this.deliveryMethod = deliveryMethod;
    }
}