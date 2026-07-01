package com.paymentplatform.dto;

public class CreateOrderByProductRequest {
    private String buyerId;
    private String productId;
    private Integer quantity;
    private String platformId;
    private String contactPhone;
    private String deliveryAddress;

    public CreateOrderByProductRequest() {}

    public CreateOrderByProductRequest(String buyerId, String productId, Integer quantity,
                                       String platformId, String contactPhone, String deliveryAddress) {
        this.buyerId = buyerId;
        this.productId = productId;
        this.quantity = quantity;
        this.platformId = platformId;
        this.contactPhone = contactPhone;
        this.deliveryAddress = deliveryAddress;
    }

    public String getBuyerId() { return buyerId; }
    public void setBuyerId(String buyerId) { this.buyerId = buyerId; }

    public String getProductId() { return productId; }
    public void setProductId(String productId) { this.productId = productId; }

    public Integer getQuantity() { return quantity; }
    public void setQuantity(Integer quantity) { this.quantity = quantity; }

    public String getPlatformId() { return platformId; }
    public void setPlatformId(String platformId) { this.platformId = platformId; }

    public String getContactPhone() { return contactPhone; }
    public void setContactPhone(String contactPhone) { this.contactPhone = contactPhone; }

    public String getDeliveryAddress() { return deliveryAddress; }
    public void setDeliveryAddress(String deliveryAddress) { this.deliveryAddress = deliveryAddress; }
}
