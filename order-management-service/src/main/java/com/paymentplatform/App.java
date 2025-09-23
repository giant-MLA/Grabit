package com.paymentplatform;

import java.util.Map;
import java.util.function.Consumer;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.cloud.openfeign.EnableFeignClients;
import org.springframework.context.annotation.Bean;
import org.springframework.data.jpa.repository.config.EnableJpaAuditing;
import org.springframework.data.jpa.repository.config.EnableJpaRepositories;
import org.springframework.kafka.annotation.EnableKafka;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.EnableTransactionManagement;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.paymentplatform.domain.model.OrderStatus;
import com.paymentplatform.service.OrderService;
import com.paymentplatform.repository.OrderRepository;
import com.paymentplatform.service.OrderStateMachine;

@SpringBootApplication
@EnableJpaAuditing
@EnableKafka
@EnableFeignClients
@EnableTransactionManagement
@EnableJpaRepositories(basePackages = "com.paymentplatform.repository")
@Component

public class App {
    public static void main(String[] args) {
        SpringApplication.run(App.class, args);
    }

    @Bean
    public Consumer<String> handlePaymentEvent(OrderService orderService, OrderRepository orderRepository, OrderStateMachine stateMachine) {
        ObjectMapper mapper = new ObjectMapper();
        return message -> {
            try {
                Map<String, String> event = mapper.readValue(message, new TypeReference<Map<String, String>>() {});
                String orderId = event.get("orderId");
                String status = event.get("status");

                switch (status) {
                    case "RESERVED":
                        // For RESERVED status, we need to update the order status to PAYMENT_RESERVED
                        orderRepository.findById(orderId).ifPresent(order -> {
                            if (stateMachine.isValidTransition(order, OrderStatus.PAYMENT_RESERVED)) {
                                stateMachine.transition(order, OrderStatus.PAYMENT_RESERVED);
                                orderRepository.save(order);
                            }
                        });
                        break;
                    case "COMPLETED":
                        orderService.confirmOrder(orderId);
                        break;
                    case "CANCELLED":
                        orderService.cancelOrder(orderId);
                        break;
                    default:
                        System.err.println("Unknown payment status: " + status);
                        break;
                }
            } catch (Exception e) {
                System.err.println("Error processing payment event: " + e.getMessage());
            }
        };
    }
}
