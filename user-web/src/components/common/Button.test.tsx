import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import Button from './Button';

describe('Button component', () => {
  it('renders children and invokes onClick when enabled', async () => {
    const onClick = vi.fn();
    render(<Button onClick={onClick}>Đặt vé</Button>);
    await userEvent.click(screen.getByRole('button', { name: 'Đặt vé' }));
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it('disables button and blocks clicks while loading (double-submit guard)', async () => {
    const onClick = vi.fn();
    render(
      <Button loading onClick={onClick}>
        Thanh toán
      </Button>
    );
    const btn = screen.getByRole('button', { name: 'Thanh toán' });
    expect(btn).toBeDisabled();
    await userEvent.click(btn);
    expect(onClick).not.toHaveBeenCalled();
  });
});
