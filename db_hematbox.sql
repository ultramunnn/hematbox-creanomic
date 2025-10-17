-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Generation Time: Oct 17, 2025 at 05:47 PM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.2.12

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `db_hematbox`
--

-- --------------------------------------------------------

--
-- Table structure for table `businesses`
--

CREATE TABLE `businesses` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `business_name` varchar(150) NOT NULL,
  `address` text DEFAULT NULL,
  `latitude` decimal(10,8) DEFAULT NULL,
  `longitude` decimal(11,8) DEFAULT NULL,
  `phone_number` varchar(20) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `image_url` varchar(255) DEFAULT NULL,
  `description` text DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `businesses`
--

INSERT INTO `businesses` (`id`, `user_id`, `business_name`, `address`, `latitude`, `longitude`, `phone_number`, `created_at`, `updated_at`, `image_url`, `description`) VALUES
(1, 2, 'toko mas aldi', 'Jl. Contoh 175847', -7.95687362, 112.61207723, '08123456789', '2025-09-21 16:33:46.055', '2025-10-03 14:26:29.192', 'uploads/business/1758640972-download (1).jpeg', ''),
(2, 2, 'Toko Timun', 'Jl. Contoh 123', -7.95687362, 112.61207723, '08123456789', '2025-09-21 16:36:57.799', '2025-09-21 16:43:44.227', NULL, NULL),
(16, 6, 'Toko Bu Pelangi', 'de\' Cluster Sigura Gura, Ketawanggede, Malang, Kota Malang, East Java, Java, Indonesia', -7.95107040, 112.60289310, '085995555556', '2025-10-04 04:50:26.759', '2025-10-04 06:40:19.334', 'uploads\\business\\1759554080-WhatsApp Image 2025-10-04 at 11.23.46.jpeg', ''),
(17, 8, 'Toko Naila', 'Taman Sulfat, Purwantoro, Malang, Kota Malang, East Java, Java, Indonesia', -7.96284660, 112.64928690, '088555759555', '2025-10-04 10:52:36.143', '2025-10-04 10:52:36.143', 'uploads/business/1759575156-WhatsApp-Image-2025-10-04-at-17.51.03.jpeg', ''),
(18, 11, 'Toko Mbak Nurin', 'Alun-Alun Nganjuk, Nganjuk, East Java, Java, Indonesia', -7.60242460, 111.90101950, '088555759555', '2025-10-09 15:56:56.067', '2025-10-10 03:38:47.438', 'uploads/business/1760025416-WhatsApp-Image-2025-10-04-at-17.51.03.jpeg', ''),
(19, 12, 'Toko mbak Naura', 'belikopi., 1, Jalan Hasanuddin, Cabean, Pelem, Ngawi, East Java, Java, 63211, Indonesia', -7.40477330, 111.44556630, '089499876663', '2025-10-13 06:24:08.790', '2025-10-13 13:15:28.683', 'uploads/business/1760361246-WhatsApp Image 2025-10-04 at 17.51.03.jpeg', 'Toko Mbak Naura'),
(20, 13, 'Toko mas richard', 'Tunjungan Plaza, Jalan Tunjungan, RW 10, Kedungdoro, Tegalsari, Surabaya, East Java, Java, 60011, Indonesia', -7.26238690, 112.73900600, '089555554545', '2025-10-13 12:35:46.654', '2025-10-13 13:16:23.862', 'uploads/business/1760361383-WhatsApp Image 2025-10-11 at 23.26.12.jpeg', 'Toko Makanan Mas Richard Widodo'),
(21, 4, 'Toko Bro Aldi', 'Kediri City, East Java, Java, Indonesia', -7.81110570, 112.00460510, '081234567890', '2025-10-14 13:13:21.800', '2025-10-14 13:13:21.800', '', ''),
(22, 1, 'Toko Pak Munir', 'Surabaya, East Java, Java, Indonesia', -7.24628360, 112.73776740, '081554559395', '2025-10-14 13:47:47.317', '2025-10-14 13:47:47.317', '', '');

-- --------------------------------------------------------

--
-- Table structure for table `offers`
--

CREATE TABLE `offers` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `business_id` bigint(20) UNSIGNED NOT NULL,
  `title` varchar(150) NOT NULL,
  `description` text DEFAULT NULL,
  `price` decimal(10,2) DEFAULT NULL,
  `total_portion` bigint(20) DEFAULT NULL,
  `remaining_portion` bigint(20) DEFAULT NULL,
  `pickup_start` datetime(3) DEFAULT NULL,
  `pickup_end` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `image_url` varchar(255) DEFAULT NULL,
  `status` varchar(20) DEFAULT 'tidak_aktif'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `offers`
--

INSERT INTO `offers` (`id`, `business_id`, `title`, `description`, `price`, `total_portion`, `remaining_portion`, `pickup_start`, `pickup_end`, `created_at`, `updated_at`, `image_url`, `status`) VALUES
(7, 2, 'Magic Box Nasi Goreng', 'Paket surplus makan malam hemat', 15000.00, 20, 0, '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000', '2025-09-23 13:56:21.526', '2025-10-09 14:10:15.986', 'uploads/offers/1758635781-download.jpeg', 'tidak_aktif'),
(8, 2, 'Magic Box Nasi Goreng', 'Paket surplus makan malam hemat', 15000.00, 20, 20, '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000', '2025-09-23 13:56:22.152', '2025-09-23 13:56:22.152', 'uploads/offers/1758635782-download.jpeg', 'aktif'),
(9, 2, 'Magic Box Nasi Goreng', 'Paket surplus makan malam hemat', 15000.00, 20, 5, '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000', '2025-09-23 14:54:44.650', '2025-09-28 05:53:08.616', '', 'aktif'),
(10, 2, 'Magic Box Nasi Goreng', 'Paket surplus makan malam hemat', 15000.00, 20, 20, '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000', '2025-09-23 14:55:14.065', '2025-10-09 13:57:56.470', 'uploads/offers/1758639314-download.jpeg', 'aktif'),
(11, 2, 'Magic Box Nasi Goreng', 'Paket surplus makan malam hemat', 15000.00, 20, 20, '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000', '2025-09-23 16:29:01.572', '2025-09-23 16:29:01.572', 'uploads/offers/1758644941-download.jpeg', 'aktif'),
(16, 19, 'Dimsum Kak Naura', 'Dimsum kak naura', 20000.00, 3, 3, '2025-10-13 12:39:00.000', '2025-10-13 13:40:00.000', '2025-10-13 12:39:44.950', '2025-10-13 12:39:44.950', 'uploads/offers/1760359184-Shopping (4).png', 'aktif'),
(18, 19, 'Burger Kak Naura', 'Burger Kak Naura', 25000.00, 3, 3, '2025-10-16 02:28:00.000', '2025-10-16 03:29:00.000', '2025-10-16 02:28:12.686', '2025-10-16 02:28:12.686', 'uploads/offers/1760581692-food-1.png', 'aktif'),
(26, 16, 'Spaghetti Mbak Pelangi 1', 'Burger Mbak Pelangi 1', 25000.00, 3, 3, '2025-10-15 19:29:00.000', '2025-10-16 13:34:00.000', '2025-10-16 07:27:21.538', '2025-10-16 12:54:18.354', 'uploads/offers/1760619238-food-2.png', 'aktif'),
(27, 18, 'Mie Bu Nurin', 'Mie Bu Nurin', 25000.00, 2, 2, '2025-10-15 19:16:00.000', '2025-10-16 02:23:00.000', '2025-10-16 12:16:23.407', '2025-10-16 12:18:01.224', 'uploads/offers/1760616983-food-2.png', 'aktif'),
(28, 16, 'Seblak Mbak Pelangi', 'Seblak Mbak Pelangi', 20000.00, 5, 5, '2025-10-17 03:11:00.000', '2025-10-17 07:16:00.000', '2025-10-17 13:11:33.054', '2025-10-17 13:12:00.088', 'uploads/offers/1760706703-food-2.png', 'aktif');

-- --------------------------------------------------------

--
-- Table structure for table `password_resets`
--

CREATE TABLE `password_resets` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `token` varchar(255) NOT NULL,
  `expires_at` datetime(3) NOT NULL,
  `created_at` datetime(3) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `password_resets`
--

INSERT INTO `password_resets` (`id`, `user_id`, `token`, `expires_at`, `created_at`) VALUES
(3, 2, '37535675-f944-4a7c-ba54-bffe6088f880', '2025-09-27 15:42:45.338', '2025-09-27 14:42:45.339');

-- --------------------------------------------------------

--
-- Table structure for table `reservations`
--

CREATE TABLE `reservations` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `user_id` bigint(20) UNSIGNED NOT NULL,
  `offer_id` bigint(20) UNSIGNED NOT NULL,
  `quantity` bigint(20) NOT NULL,
  `status` enum('pending','confirmed','cancelled','completed') DEFAULT 'pending',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `order_code` varchar(50) NOT NULL,
  `pickup_start` datetime(3) NOT NULL,
  `pickup_end` datetime(3) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `reservations`
--

INSERT INTO `reservations` (`id`, `user_id`, `offer_id`, `quantity`, `status`, `created_at`, `updated_at`, `order_code`, `pickup_start`, `pickup_end`) VALUES
(1, 1, 10, 1, 'pending', '2025-10-08 09:19:42.877', '2025-10-08 09:19:42.877', 'HB-1759915182876658680', '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000'),
(2, 1, 10, 1, 'pending', '2025-10-08 09:21:59.488', '2025-10-08 09:21:59.488', 'HB-QZWD', '2025-09-25 17:00:00.000', '2025-09-25 20:00:00.000'),
(15, 9, 7, 2, 'pending', '2025-10-13 02:07:57.713', '2025-10-13 02:07:57.713', 'HB-VR4IVE', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(16, 10, 10, 1, 'pending', '2025-10-13 14:47:06.081', '2025-10-13 14:47:06.081', 'HB-5HBZ9R', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(17, 10, 10, 1, 'pending', '2025-10-13 14:47:19.439', '2025-10-13 14:47:19.439', 'HB-D4UVC8', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(18, 10, 16, 1, 'pending', '2025-10-13 15:29:55.161', '2025-10-13 15:29:55.161', 'HB-72I1TZ', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(19, 10, 10, 1, 'pending', '2025-10-14 02:51:09.814', '2025-10-14 02:51:09.814', 'HB-SBH29Y', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(20, 10, 16, 1, 'confirmed', '2025-10-14 02:51:37.440', '2025-10-14 07:17:39.966', 'HB-D5GAKF', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(23, 14, 10, 1, 'pending', '2025-10-14 11:19:27.822', '2025-10-14 11:19:27.822', 'HB-BZAWO0', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(28, 14, 16, 1, 'pending', '2025-10-14 15:23:28.328', '2025-10-14 15:23:28.328', 'HB-OV2JVJ', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(32, 6, 26, 1, 'pending', '2025-10-16 13:00:55.598', '2025-10-16 13:00:55.598', 'HB-HSYON6', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(33, 14, 26, 1, 'pending', '2025-10-17 13:08:27.344', '2025-10-17 13:08:27.344', 'HB-LKZXWK', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000'),
(34, 14, 26, 1, 'completed', '2025-10-17 13:09:51.902', '2025-10-17 13:11:00.855', 'HB-M9NJI8', '0000-00-00 00:00:00.000', '0000-00-00 00:00:00.000');

-- --------------------------------------------------------

--
-- Table structure for table `transactions`
--

CREATE TABLE `transactions` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `reservation_id` bigint(20) UNSIGNED DEFAULT NULL,
  `invoice_code` varchar(255) NOT NULL,
  `amount` decimal(10,2) NOT NULL,
  `service_fee` decimal(10,2) DEFAULT 0.00,
  `payment_method` varchar(50) DEFAULT NULL,
  `payment_status` varchar(50) NOT NULL DEFAULT 'pending',
  `payment_gateway_response` text DEFAULT NULL,
  `paid_at` datetime(3) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `transactions`
--

INSERT INTO `transactions` (`id`, `created_at`, `updated_at`, `deleted_at`, `reservation_id`, `invoice_code`, `amount`, `service_fee`, `payment_method`, `payment_status`, `payment_gateway_response`, `paid_at`) VALUES
(2, '2025-10-13 02:07:57.715', '2025-10-13 02:07:57.715', NULL, 15, 'HB-VR4IVE', 32000.00, 2000.00, 'cash_on_pickup', 'pending', '', NULL),
(3, '2025-10-13 14:47:06.088', '2025-10-13 14:47:06.088', NULL, 16, 'HB-5HBZ9R', 17000.00, 2000.00, 'gopay', 'pending', '', NULL),
(4, '2025-10-13 14:47:19.439', '2025-10-13 14:47:19.439', NULL, 17, 'HB-D4UVC8', 17000.00, 2000.00, 'cod', 'pending', '', NULL),
(5, '2025-10-13 15:29:55.163', '2025-10-13 15:29:55.163', NULL, 18, 'HB-72I1TZ', 22000.00, 2000.00, 'cash_on_pickup', 'pending', '', NULL),
(6, '2025-10-14 02:51:09.818', '2025-10-14 02:51:09.818', NULL, 19, 'HB-SBH29Y', 17000.00, 2000.00, 'ovo', 'pending', '', NULL),
(7, '2025-10-14 02:51:37.442', '2025-10-14 02:51:37.442', NULL, 20, 'HB-D5GAKF', 22000.00, 2000.00, 'dana', 'pending', '', NULL),
(10, '2025-10-14 11:19:27.823', '2025-10-14 11:19:27.823', NULL, 23, 'HB-BZAWO0', 17000.00, 2000.00, 'cash_on_pickup', 'pending', '', NULL),
(15, '2025-10-14 15:23:28.329', '2025-10-14 15:23:28.329', NULL, 28, 'HB-OV2JVJ', 22000.00, 2000.00, 'gopay', 'pending', '', NULL),
(19, '2025-10-16 13:00:55.599', '2025-10-16 13:00:55.599', NULL, 32, 'HB-HSYON6', 27000.00, 2000.00, 'ovo', 'pending', '', NULL),
(20, '2025-10-17 13:08:27.347', '2025-10-17 13:08:27.347', NULL, 33, 'HB-LKZXWK', 27000.00, 2000.00, 'cash_on_pickup', 'pending', '', NULL),
(21, '2025-10-17 13:09:51.903', '2025-10-17 13:11:00.850', NULL, 34, 'HB-M9NJI8', 27000.00, 2000.00, 'dana', 'Lunas', '', NULL);

-- --------------------------------------------------------

--
-- Table structure for table `users`
--

CREATE TABLE `users` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `name` varchar(100) DEFAULT NULL,
  `email` varchar(150) DEFAULT NULL,
  `password_hash` varchar(255) DEFAULT NULL,
  `role` enum('business','consumer') DEFAULT NULL,
  `phone_number` varchar(20) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `avatar_url` varchar(255) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `users`
--

INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `phone_number`, `created_at`, `updated_at`, `avatar_url`) VALUES
(1, 'munir', 'munir@example.com', '$2a$10$upSREk5qgmbJ/A26QiObwegj2GOYyewy7WpdNsnkL8RzFkudBD1ZG', 'business', '081554559395', '2025-09-18 15:36:22.095', '2025-09-21 18:38:00.384', NULL),
(2, 'Kang Aldi', 'Aldi@example.com', '$2a$10$upSREk5qgmbJ/A26QiObwegj2GOYyewy7WpdNsnkL8RzFkudBD1ZG', 'business', '08123456789', '2025-09-21 15:45:52.254', '2025-09-23 17:04:01.876', NULL),
(3, 'widodo', 'widodo@gmail.com', '$2a$10$1q9tAQu2mYEaRZQWPwQthu76xr.2QTJVneEFMNp666tkxUWLGklle', 'consumer', '081234567890', '2025-10-02 13:34:41.848', '2025-10-04 13:50:46.982', 'uploads/avatars/1759585846-WhatsApp-Image-2025-10-04-at-11.23.46.jpeg'),
(4, 'aldi', 'aldi123@gmail.com', '$2a$10$BR2LM7J3Jw5R4ON6TDx0xuIO7Qa5yrXM905HKqQHd3ItL4Z8x0BEW', 'business', '081234567890', '2025-10-02 15:31:13.390', '2025-10-02 15:31:13.390', NULL),
(5, 'Sugeng Aldi Widodo', 'aldiwidodo330@gmail.com', '$2a$10$13RQGzO6g1KFUcDjuQ8caOyomRGxl1g11MNSmCltTsMwD9/Wx0L4O', 'consumer', '085953759666', '2025-10-02 15:57:36.983', '2025-10-14 11:16:47.281', 'uploads/avatars/1760440607-WhatsApp-Image-2025-10-11-at-23.26.12.jpeg'),
(6, 'rainbow', 'rainbow@gmail.com', '$2a$10$qKnNVZJeSQ9skA7ugbogfOhRMvCPos1zM/kTMA4Ou5TU/Hlc3JpLS', 'business', '085995555556', '2025-10-02 15:59:57.793', '2025-10-02 15:59:57.793', NULL),
(8, 'Nayla Sarah', 'naila@gmail.com', '$2a$10$SaYynEdbXJ5I6FpXQPLHRuptfEYTLN01TW0V6T8NOjMOoMQcpQVUW', 'business', '088555759555', '2025-10-04 10:49:09.480', '2025-10-04 10:49:09.480', NULL),
(9, 'Amanda Dewi', 'amanda@gmail.com', '$2a$10$asxdhhQOiE32AkRpc7B53uoehZoCnkTLtW0eFSfOGsTCJCx0L9UsK', 'consumer', '082357889671', '2025-10-04 10:55:29.384', '2025-10-11 02:34:31.189', 'uploads/avatars/1759628616-WhatsApp-Image-2025-10-04-at-11.23.46.jpeg'),
(10, 'salwa najwa', 'salwa@gmail.com', '$2a$10$Xr6EPVpad24R9JPhsDHa..AttyQud1Y8DJLIJhTO6qagChRZAxzSa', 'consumer', '089245607080', '2025-10-04 13:52:26.061', '2025-10-14 03:21:55.422', 'uploads/avatars/1759659968-WhatsApp-Image-2025-10-04-at-17.51.03.jpeg'),
(11, 'Nurin', 'nurin86@gmail.com', '$2a$10$SICsB4CW4U78G6LGQXRSiuiyRMt/z1KfKXhDWl.vo7GiDen/poWqe', 'business', '088555759555', '2025-10-09 14:29:52.626', '2025-10-09 14:29:52.626', ''),
(12, 'naura', 'naura@gmail.com', '$2a$10$Waw6.t1s5wZDyqHEIouZ5.qu93mNRCXLXRQ4akRIrZGRuX4o8JzcK', 'business', '089499876663', '2025-10-13 06:22:19.568', '2025-10-13 06:22:19.568', ''),
(13, 'richard widodo', 'richard123@gmail.com', '$2a$10$ZGtBh6NoQk3hHEiR39Hg9.V1RNE88V6Xpo2cL1jYcVkp5QqZXeO3u', 'business', '089555554545', '2025-10-13 12:34:16.277', '2025-10-13 12:34:16.277', ''),
(14, 'natasya zenobi', 'zenobi@gmail.com', '$2a$10$qHDpYWXDZi.dKNMe2msl8OHnpN3tMwlbX2arrZLS/Orq7twaxOpJK', 'consumer', '089535758575', '2025-10-14 11:17:57.837', '2025-10-14 11:18:45.558', 'uploads/avatars/1760440725-WhatsApp-Image-2025-10-04-at-17.51.03.jpeg');

--
-- Indexes for dumped tables
--

--
-- Indexes for table `businesses`
--
ALTER TABLE `businesses`
  ADD PRIMARY KEY (`id`),
  ADD KEY `fk_businesses_user` (`user_id`);

--
-- Indexes for table `offers`
--
ALTER TABLE `offers`
  ADD PRIMARY KEY (`id`),
  ADD KEY `fk_businesses_offers` (`business_id`);

--
-- Indexes for table `password_resets`
--
ALTER TABLE `password_resets`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `idx_password_resets_token` (`token`);

--
-- Indexes for table `reservations`
--
ALTER TABLE `reservations`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uni_reservations_order_code` (`order_code`),
  ADD KEY `fk_reservations_offer` (`offer_id`),
  ADD KEY `fk_reservations_user` (`user_id`);

--
-- Indexes for table `transactions`
--
ALTER TABLE `transactions`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `idx_transactions_invoice_code` (`invoice_code`),
  ADD KEY `idx_transactions_deleted_at` (`deleted_at`),
  ADD KEY `fk_reservations_transaction` (`reservation_id`);

--
-- Indexes for table `users`
--
ALTER TABLE `users`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uni_users_email` (`email`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `businesses`
--
ALTER TABLE `businesses`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=23;

--
-- AUTO_INCREMENT for table `offers`
--
ALTER TABLE `offers`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=29;

--
-- AUTO_INCREMENT for table `password_resets`
--
ALTER TABLE `password_resets`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=5;

--
-- AUTO_INCREMENT for table `reservations`
--
ALTER TABLE `reservations`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=35;

--
-- AUTO_INCREMENT for table `transactions`
--
ALTER TABLE `transactions`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=22;

--
-- AUTO_INCREMENT for table `users`
--
ALTER TABLE `users`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=15;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `businesses`
--
ALTER TABLE `businesses`
  ADD CONSTRAINT `fk_businesses_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Constraints for table `offers`
--
ALTER TABLE `offers`
  ADD CONSTRAINT `fk_businesses_offers` FOREIGN KEY (`business_id`) REFERENCES `businesses` (`id`);

--
-- Constraints for table `reservations`
--
ALTER TABLE `reservations`
  ADD CONSTRAINT `fk_reservations_offer` FOREIGN KEY (`offer_id`) REFERENCES `offers` (`id`) ON DELETE CASCADE,
  ADD CONSTRAINT `fk_reservations_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);

--
-- Constraints for table `transactions`
--
ALTER TABLE `transactions`
  ADD CONSTRAINT `fk_reservations_transaction` FOREIGN KEY (`reservation_id`) REFERENCES `reservations` (`id`) ON DELETE CASCADE,
  ADD CONSTRAINT `fk_transactions_reservation` FOREIGN KEY (`reservation_id`) REFERENCES `reservations` (`id`);
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
