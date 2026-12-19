class Solver {
    // Four-decimal-place chunks used when the floating-point sign is uncertain.
    static final int[] R = {14655, 7123, 1876, 7680, 2665, 6731, 2252, 1993, 9108, 255, 7756, 8472};
    static final int[] R2 = {21478, 9903, 5704, 7873, 5402, 6214, 9649, 3098, 7364, 9167, 6615, 370};

    static boolean nonnegative(long a, long b, long c) {
        if (b == 0 && c == 0) return a >= 0;
        double approx = a+1.465571231876768*b+2.1478990357047874*c;
        long bound = Math.abs(b)+Math.abs(c);
        if (Math.abs(approx) > 1e-14*(Math.abs(a)+bound)) return approx > 0;
        long v = a;
        for (int i = 0; i < 12; ++i) {
            v = 10000*v+R[i]*b+R2[i]*c;
            if (v > bound || v < -bound) return v > 0;
        }
        throw new ArithmeticException("insufficient precision");
    }

    static long solve(long n) {
        long[] x = new long[100], y = new long[100], z = new long[100];
        x[0] = 1;
        y[0] = z[0] = 0;
        int size = 0;
        while (nonnegative(n*n-x[size], -y[size], -z[size])) {
            x[size+1] = z[size];
            y[size+1] = x[size];
            z[size+1] = y[size]+z[size];
            ++size;
        }
        long total = 0;
        for (long j = 1; j <= n; j++) {
            long a = j*j, b = 0, c = 0;
            int i = size-1;
            while (i >= 0) {
                if (nonnegative(a-x[i], b-y[i], c-z[i])) {
                    a -= x[i];
                    b -= y[i];
                    c -= z[i];
                    ++total;
                    i -= 3;
                } else --i;
            }
            // Shift the exact remainder, counting fractional digits until zero.
            while (a != 0 || b != 0 || c != 0) {
                long next = b+c;
                b = a;
                a = c;
                c = next;
                if (++i >= 0 && nonnegative(a-1, b, c)) {
                    --a;
                    ++total;
                    i = -3;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000));
    }
}
