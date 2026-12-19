//
// Created by jgj52 on 12/19/26.
//

#ifndef CRAFTD_RSA_H
#define CRAFTD_RSA_H

EVP_PKEY *rsa_generate_key(size_t bits);

int rsa_encrypt_oaep(EVP_PKEY *pkey, const unsigned char *plaintext, size_t pt_len, unsigned char **ciphertext, size_t *ct_len);
int rsa_decrypt_oaep(EVP_PKEY *pkey, const unsigned char *ciphertext, size_t ct_len, unsigned char **plaintext, size_t *pt_len);

int rsa_pubkey_der(EVP_PKEY *pkey, unsigned char **out_der, size_t *out_len);

#endif //CRAFTD_RSA_H
