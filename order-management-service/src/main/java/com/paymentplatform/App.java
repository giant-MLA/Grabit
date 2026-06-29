package com.paymentplatform;

import com.paymentplatform.config.IdempotencyKeyFilter;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.web.servlet.FilterRegistrationBean;
import org.springframework.cloud.openfeign.EnableFeignClients;
import org.springframework.context.annotation.Bean;
import org.springframework.data.jpa.repository.config.EnableJpaAuditing;
import org.springframework.data.jpa.repository.config.EnableJpaRepositories;
import org.springframework.kafka.annotation.EnableKafka;
import org.springframework.scheduling.annotation.EnableScheduling;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.EnableTransactionManagement;

@SpringBootApplication
@EnableJpaAuditing
@EnableKafka
@EnableFeignClients
@EnableScheduling
@EnableTransactionManagement
@EnableJpaRepositories(basePackages = "com.paymentplatform.repository")
@Component
public class App {
    public static void main(String[] args) {
        SpringApplication.run(App.class, args);
    }

    @Bean
    public FilterRegistrationBean<IdempotencyKeyFilter> requestIdFilter() {
        FilterRegistrationBean<IdempotencyKeyFilter> reg = new FilterRegistrationBean<>();
        reg.setFilter(new IdempotencyKeyFilter());
        reg.addUrlPatterns("/*");
        return reg;
    }
}
