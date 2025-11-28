package com.paymentplatform.service;

import com.paymentplatform.domain.model.Product;
import com.paymentplatform.dto.ProductRequest;
import com.paymentplatform.dto.ProductResponse;
import com.paymentplatform.repository.ProductRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.ZonedDateTime;
import java.util.List;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
public class ProductService {

    private final ProductRepository productRepository;

    public ProductService(ProductRepository productRepository) {
        this.productRepository = productRepository;
    }

    @Transactional
    public ProductResponse createProduct(ProductRequest request) {
        Product product = new Product();
        product.setProductId(UUID.randomUUID().toString());
        product.setSellerId(request.getSellerId());
        product.setName(request.getName());
        product.setDescription(request.getDescription());
        product.setPrice(request.getPrice());
        product.setCurrencyCode(request.getCurrencyCode() != null ? request.getCurrencyCode() : "TZS");
        product.setCategory(request.getCategory());
        product.setStockQuantity(request.getStockQuantity() != null ? request.getStockQuantity() : 0);
        product.setSku(request.getSku());
        product.setImageUrl(request.getImageUrl());
        product.setIsActive(true);
        product.setCreatedAt(ZonedDateTime.now());
        product.setUpdatedAt(ZonedDateTime.now());

        product = productRepository.save(product);
        return mapToResponse(product);
    }

    @Transactional
    public ProductResponse updateProduct(String productId, ProductRequest request) {
        Product product = productRepository.findById(productId)
                .orElseThrow(() -> new IllegalArgumentException("Product not found: " + productId));

        if (request.getName() != null)
            product.setName(request.getName());
        if (request.getDescription() != null)
            product.setDescription(request.getDescription());
        if (request.getPrice() != null)
            product.setPrice(request.getPrice());
        if (request.getCurrencyCode() != null)
            product.setCurrencyCode(request.getCurrencyCode());
        if (request.getCategory() != null)
            product.setCategory(request.getCategory());
        if (request.getStockQuantity() != null)
            product.setStockQuantity(request.getStockQuantity());
        if (request.getSku() != null)
            product.setSku(request.getSku());
        if (request.getImageUrl() != null)
            product.setImageUrl(request.getImageUrl());

        product.setUpdatedAt(ZonedDateTime.now());

        product = productRepository.save(product);
        return mapToResponse(product);
    }

    public ProductResponse getProduct(String productId) {
        Product product = productRepository.findById(productId)
                .orElseThrow(() -> new IllegalArgumentException("Product not found: " + productId));
        return mapToResponse(product);
    }

    public List<ProductResponse> getAllProducts() {
        return productRepository.findByIsActive(true).stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    public List<ProductResponse> getProductsBySeller(String sellerId) {
        return productRepository.findBySellerIdAndIsActive(sellerId, true).stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    public List<ProductResponse> searchProducts(String searchTerm) {
        return productRepository.searchByName(searchTerm).stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    public List<ProductResponse> getProductsByCategory(String category) {
        return productRepository.findByCategory(category).stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    @Transactional
    public void deactivateProduct(String productId) {
        Product product = productRepository.findById(productId)
                .orElseThrow(() -> new IllegalArgumentException("Product not found: " + productId));
        product.setIsActive(false);
        product.setUpdatedAt(ZonedDateTime.now());
        productRepository.save(product);
    }

    private ProductResponse mapToResponse(Product product) {
        return new ProductResponse(
                product.getProductId(),
                product.getSellerId(),
                product.getName(),
                product.getDescription(),
                product.getPrice(),
                product.getCurrencyCode(),
                product.getCategory(),
                product.getStockQuantity(),
                product.getSku(),
                product.getImageUrl(),
                product.getIsActive(),
                product.getCreatedAt(),
                product.getUpdatedAt());
    }
}
