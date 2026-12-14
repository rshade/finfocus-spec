import { describe, it, expect } from 'vitest';
import { toJson, fromJson } from '@bufbuild/protobuf';
import { FocusRecordBuilder } from '../src/builders/focus-record.js';
import { ValidationError } from '../src/errors/validation-error.js';
import { FocusCostRecordSchema } from '../src/generated/finfocus/v1/focus_pb.js';

const details =
  '[{"key":"Principal","value":{"Type":"User"}},{"key":"Credential","value":{"Type":"API Key"}}]';

describe('FocusRecordBuilder FOCUS 1.5 columns', () => {
  it('sets the four FOCUS 1.5 columns', () => {
    const record = new FocusRecordBuilder()
      .withAllocatedServiceName('Compute')
      .withPrincipalId('user-0001')
      .withCredentialId('key-0001')
      .withRequesterDetails(details)
      .build();

    expect(record.allocatedServiceName).toBe('Compute');
    expect(record.principalId).toBe('user-0001');
    expect(record.credentialId).toBe('key-0001');
    expect(record.requesterDetails).toBe(details);
  });

  it.each([
    ['allocated service name', (b: FocusRecordBuilder) => b.withAllocatedServiceName(' ')],
    ['principal ID', (b: FocusRecordBuilder) => b.withPrincipalId('')],
    ['credential ID', (b: FocusRecordBuilder) => b.withCredentialId('  ')],
  ])('rejects an empty %s', (_name, set) => {
    expect(() => set(new FocusRecordBuilder())).toThrow(ValidationError);
  });

  it.each(['{"key":"Principal"}', 'null', '"x"', '[{"key":', '42', ''])(
    'rejects requester details that are not a JSON array: %s',
    (value) => {
      expect(() => new FocusRecordBuilder().withRequesterDetails(value)).toThrow(ValidationError);
    },
  );

  it('never quotes requester details in the error message', () => {
    const secret = '{"key":"Principal","value":{"Name":"Alex Example"}}';
    try {
      new FocusRecordBuilder().withRequesterDetails(secret);
      expect.fail('expected a ValidationError');
    } catch (err) {
      expect(err).toBeInstanceOf(ValidationError);
      expect(String((err as Error).message)).not.toContain('Alex Example');
    }
  });

  it('round trips the four columns through proto3 JSON', () => {
    const record = new FocusRecordBuilder()
      .withAllocatedServiceName('Compute')
      .withPrincipalId('user-0001')
      .withCredentialId('key-0001')
      .withRequesterDetails(details)
      .build();

    const json = toJson(FocusCostRecordSchema, record);
    expect(json).toMatchObject({
      allocatedServiceName: 'Compute',
      principalId: 'user-0001',
      credentialId: 'key-0001',
      requesterDetails: details,
    });
    const decoded = fromJson(FocusCostRecordSchema, json);
    expect(decoded.allocatedServiceName).toBe('Compute');
    expect(decoded.principalId).toBe('user-0001');
    expect(decoded.credentialId).toBe('key-0001');
    expect(decoded.requesterDetails).toBe(details);
  });
});
