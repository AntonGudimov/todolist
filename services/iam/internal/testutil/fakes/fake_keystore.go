package fakes

import "github.com/AntonGudimov/todolist/services/iam/internal/domain"

type FakeKeyStore struct {
	key                    domain.Key
	getActiveKeyErr        error
	verificationKeys       []domain.Key
	getVerificationKeysErr error
}

func NewFakeKeyStore(key domain.Key, getActiveKeyErr error) *FakeKeyStore {
	return &FakeKeyStore{key: key, getActiveKeyErr: getActiveKeyErr}
}

func (ks *FakeKeyStore) SetVerificationKeys(keys []domain.Key, err error) {
	ks.verificationKeys = keys
	ks.getVerificationKeysErr = err
}

func (ks *FakeKeyStore) GetSigningKey() (domain.Key, error) {
	if ks.getActiveKeyErr != nil {
		return domain.Key{}, ks.getActiveKeyErr
	}
	return ks.key, nil
}

func (ks *FakeKeyStore) GetVerificationKeys() ([]domain.Key, error) {
	if ks.getVerificationKeysErr != nil {
		return nil, ks.getVerificationKeysErr
	}
	if ks.verificationKeys != nil {
		return ks.verificationKeys, nil
	}
	return []domain.Key{ks.key}, nil
}

func (ks *FakeKeyStore) Reload() error {
	return nil
}
