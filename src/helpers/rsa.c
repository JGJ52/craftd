//
// Created by jgj52 on 12/19/26.
//
#include <openssl/rsa.h>
#include <stdlib.h>
#include <string.h>
#include <openssl/evp.h>
#include <openssl/x509.h>

EVP_PKEY *rsa_generate_key(size_t bits) {
    if (bits < 2048) {
        return NULL;
    }
    return EVP_PKEY_Q_keygen(NULL, NULL, "RSA", bits);
}

int rsa_encrypt_oaep(EVP_PKEY *pkey, const unsigned char *plaintext, size_t pt_len, unsigned char **ciphertext, size_t *ct_len) {
    if (!pkey || !plaintext || !ciphertext || !ct_len) {
        return 0;
    }

    *ciphertext = NULL;
    *ct_len = 0;

    int ok = 0;
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new(pkey, NULL);
    if (!ctx) {
        goto cleanup;
    }

    if (EVP_PKEY_encrypt_init(ctx) <= 0 ||
        EVP_PKEY_CTX_set_rsa_padding(ctx, RSA_PKCS1_OAEP_PADDING) <= 0 ||
        EVP_PKEY_CTX_set_rsa_oaep_md(ctx, EVP_sha256()) <= 0) {
        goto cleanup;
    }

    size_t req_len = 0;
    if (EVP_PKEY_encrypt(ctx, NULL, &req_len, plaintext, pt_len) <= 0) {
        goto cleanup;
    }

    unsigned char *buf = malloc(req_len);
    if (!buf) {
        goto cleanup;
    }

    if (EVP_PKEY_encrypt(ctx, buf, &req_len, plaintext, pt_len) <= 0) {
        free(buf);
        goto cleanup;
    }

    *ciphertext = buf;
    *ct_len = req_len;
    ok = 1;

cleanup:
    EVP_PKEY_CTX_free(ctx);
    return ok;
}

int rsa_decrypt_oaep(EVP_PKEY *pkey, const unsigned char *ciphertext, size_t ct_len, unsigned char **plaintext, size_t *pt_len) {
    if (!pkey || !ciphertext || !plaintext || !pt_len) {
        return 0;
    }

    *plaintext = NULL;
    *pt_len = 0;

    int ok = 0;
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new(pkey, NULL);
    if (!ctx) {
        goto cleanup;
    }

    if (EVP_PKEY_decrypt_init(ctx) <= 0 ||
        EVP_PKEY_CTX_set_rsa_padding(ctx, RSA_PKCS1_OAEP_PADDING) <= 0 ||
        EVP_PKEY_CTX_set_rsa_oaep_md(ctx, EVP_sha256()) <= 0) {
        goto cleanup;
    }

    size_t req_len = 0;
    if (EVP_PKEY_decrypt(ctx, NULL, &req_len, ciphertext, ct_len) <= 0) {
        goto cleanup;
    }

    unsigned char *buf = malloc(req_len + 1);
    if (!buf) {
        goto cleanup;
    }

    if (EVP_PKEY_decrypt(ctx, buf, &req_len, ciphertext, ct_len) <= 0) {
        free(buf);
        goto cleanup;
    }

    buf[req_len] = '\0';
    *plaintext = buf;
    *pt_len = req_len;
    ok = 1;

cleanup:
    EVP_PKEY_CTX_free(ctx);
    return ok;
}

int rsa_pubkey_der(EVP_PKEY *pkey, unsigned char **out_der, size_t *out_len) {
    if (!pkey || !out_der || !out_len) {
        return 0;
    }

    *out_der = NULL;
    *out_len = 0;

    int len = i2d_PUBKEY(pkey, NULL);
    if (len <= 0) {
        return 0;
    }

    unsigned char *buf = malloc((size_t)len);
    if (!buf) {
        return 0;
    }

    unsigned char *p = buf;
    if (i2d_PUBKEY(pkey, &p) != len) {
        free(buf);
        return 0;
    }

    *out_der = buf;
    *out_len = (size_t)len;
    return 1;
}