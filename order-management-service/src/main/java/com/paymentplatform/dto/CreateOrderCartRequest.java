package com.paymentplatform.dto;

import java.util.List;

public class CreateOrderCartRequest {
    private String buyerId;
    private String platformId;
    private String contactPhone;
    private String deliveryAddress;
    private List<CartItemDto> items;

    public CreateOrderCartRequest() {}

    public CreateOrderCartRequest(String buyerId, String platformId, String contactPhone,
                                  String deliveryAddress, List<CartItemDto> items) {
        this.buyerId = buyerId;
        this.platformId = platformId;
        this.contactPhone = contactPhone;
        this.deliveryAddress = deliveryAddress;
        this.items = items;
    }

    public String getBuyerId() { return buyerId; }
    public void setBuyerId(String buyerId) { this.buyerId = buyerId; }

    public String getPlatformId() { return platformId; }
    public void setPlatformId(String platformId) { this.platformId = platformId; }

    public String getContactPhone() { return contactPhone; }
    public void setContactPhone(String contactPhone) { this.contactPhone = contactPhone; }

    public String getDeliveryAddress() { return deliveryAddress; }
    public void setDeliveryAddress(String deliveryAddress) { this.deliveryAddress = deliveryAddress; }

    public List<CartItemDto> getItems() { return items; }
    public void setItems(List<CartItemDto> items) { this.items = items; }

    public static class CartItemDto {
        private String productId;
        private Integer quantity;

        public CartItemDto() {}

        public CartItemDto(String productId, Integer quantity) {
            this.productId = productId;
            this.quantity = quantity;
        }

        public String getProductId() { return productId; }
        public void setProductId(String productId) { this.productId = productId; }

        public Integer getQuantity() { return quantity; }
        public void setQuantity(Integer quantity) { this.quantity = quantity; }
    }
}
