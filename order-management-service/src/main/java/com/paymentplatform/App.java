package com.paymentplatform;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.cloud.openfeign.EnableFeignClients;
import org.springframework.data.jpa.repository.config.EnableJpaAuditing;
import org.springframework.data.jpa.repository.config.EnableJpaRepositories;
import org.springframework.kafka.annotation.EnableKafka;
import org.springframework.transaction.annotation.EnableTransactionManagement;

@SpringBootApplication
@EnableJpaAuditing
@EnableKafka
@EnableFeignClients
@EnableTransactionManagement
@EnableJpaRepositories(basePackages = "com.paymentplatform.repository")

public class App {
    public static void main(String[] args) {
        SpringApplication.run(App.class, args);
    }
}
