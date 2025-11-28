package com.paymentplatform.dto;

import jakarta.validation.constraints.*;
import java.math.BigDecimal;

public class CreateOrderRequest {
    
    @NotBlank(message = "Buyer ID is required")
    @Size(max = 50, message = "Buyer ID must not exceed 50 characters")
    private String buyerId;
    
    @NotBlank(message = "Seller ID is required")
    @Size(max = 50, message = "Seller ID must not exceed 50 characters")
    private String sellerId;
    
    @NotBlank(message = "Platform ID is required")
    @Size(max = 50, message = "Platform ID must not exceed 50 characters")
    private String platformId;
    
    @NotNull(message = "Amount is required")
    @DecimalMin(value = "0.01", message = "Amount must be greater than 0")
    @Digits(integer = 13, fraction = 2, message = "Amount format is invalid")
    private BigDecimal amount;
    @Digits(integer = 13, fraction = 2, message = "Transaction fee format is invalid")
    private BigDecimal transactionFee;
    
    @Size(max = 5000, message = "Product details must not exceed 5000 characters")
    private String productDetails;

    private  String currencyCode = "TZS";

    private String deliveryAddress;

    private String contactPhone;

    // Constructors
    public CreateOrderRequest() {}
    
    public CreateOrderRequest(String buyerId, String sellerId, String platformId, 
                             BigDecimal amount,BigDecimal transactionFee,String productDetails,
                             String deliveryAddress, String contactPhone ) {
        this.buyerId = buyerId;
        this.sellerId = sellerId;
        this.platformId = platformId;
        this.amount = amount;
        this.transactionFee = transactionFee;
        this.productDetails = productDetails;
        this.deliveryAddress = deliveryAddress;
        this.contactPhone = contactPhone;
    }
    
    // Getters and Setters
    public String getBuyerId() { return buyerId; }
    public void setBuyerId(String buyerId) { this.buyerId = buyerId; }
    
    public String getSellerId() { return sellerId; }
    public void setSellerId(String sellerId) { this.sellerId = sellerId; }
    
    public String getPlatformId() { return platformId; }
    public void setPlatformId(String platformId) { this.platformId = platformId; }
    
    public BigDecimal getAmount() { return amount; }
    public void setAmount(BigDecimal amount) { this.amount = amount; }
    
    public String getProductDetails() { return productDetails; }
    public void setProductDetails(String productDetails) { this.productDetails = productDetails; }

    public String getCurrencyCode() {
        return currencyCode;
    }

    public void setCurrencyCode(String currencyCode) {
        this.currencyCode = currencyCode;
    }

    public BigDecimal getTransactionFee() { return transactionFee; }
    public void setTransactionFee(BigDecimal transactionFee) { this.transactionFee = transactionFee;}

    public void setDeliveryAddress(String deliveryAddress) {
        this.deliveryAddress = deliveryAddress;

    }
    
    public String getDeliveryAddress() {
        return deliveryAddress;
    }

    public void setContactPhone(String contactPhone) {

        this.contactPhone = contactPhone;
    }
    
    public String getContactPhone() {
        return contactPhone;
    }
}