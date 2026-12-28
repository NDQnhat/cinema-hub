import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { StatCard } from './StatCard';

describe('StatCard component', () => {
  it('renders title, formatted value, and icon', () => {
    render(<StatCard title="Tổng doanh thu" value="12.500.000đ" valueColor="text-green-400" icon="₫" />);
    expect(screen.getByText('Tổng doanh thu')).toBeInTheDocument();
    expect(screen.getByText('12.500.000đ')).toBeInTheDocument();
    expect(screen.getByText('₫')).toBeInTheDocument();
  });
});
