class Solver {
    static int mask(long x, int base) {
        int bits = 0;
        while (x > 0) {
            bits |= 1 << (int)(x%base);
            x /= base;
        }
        return bits;
    }

    static void search(int n, long x, int unused, int[] table, long[] result) {
        if (unused != 0) {
            int left = Integer.bitCount(unused);
            if (n%2 == 0 && 3 <= left && left <= 5) {
                // The low base-(n-1) digits include a forced zero.
                long width = 1, unit = 1;
                for (int i = 0; i < left; i++) {
                    width *= n;
                    unit *= n-1;
                }
                long hi = ((x+1)*width-1)/unit;
                boolean possible = false;
                for (long h = x*width/unit; h <= hi; h++) {
                    int missing = (1 << (n-1))-2;
                    for (long q = h; q != 0; q /= table.length)
                        missing &= ~table[(int)(q%table.length)];
                    if (Integer.bitCount(missing) < left) {
                        possible = true;
                        break;
                    }
                }
                if (!possible) return;
            }
            for (int choices = unused; choices != 0 && result[0] > 0; choices &= choices-1) {
                int digit = Integer.numberOfTrailingZeros(choices);
                search(n, x*n + digit, unused ^ (1 << digit), table, result);
            }
            return;
        }
        // For even n, base n-1 already has a zero in the units place.
        int b = n-1, size = table.length;
        int bits = 1;
        if (n%2 == 0) {
            for (long q = x/b; q > 0; q /= size)
                bits |= table[(int)(q%size)];
        } else {
            bits = mask(x, b);
        }
        if (bits != (1 << b)-1) return;
        for (int base = n-2; base >= 2; --base)
            if (mask(x, base) != (1 << base)-1) return;
        --result[0];
        result[1] += x;
    }

    static long solve(int n, int count) {
        int b = n-1, size = b*b*b*b;
        int[] table = new int[size];
        for (int i = 0; i < size; ++i) table[i] = mask(i, b);
        long[] result = {count, 0};
        for (int first = 1; first < n; ++first)
            search(n, first, ((1 << n)-1) ^ (1 << first), table, result);
        if (result[0] != 0) throw new IllegalArgumentException("need longer numbers");
        return result[1];
    }

    public static void main(String[] args) {
        System.out.println(solve(12, 10));
    }
}
