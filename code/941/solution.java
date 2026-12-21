class Solver {
    static final long limit = 1000000000000L, mod = 1234567891;

    static long power(int e) {
        long x = 1;
        while (e-- > 0) x *= 10;
        return x;
    }

    // Return the greatest necklace <= x, packed with its block length.
    static long floorBlock(long x) {
        int[] digits = new int[12];
        while (true) {
            long y = x;
            for (int j = 11; j >= 0; --j) {
                digits[j] = (int)(y%10);
                y /= 10;
            }
            int p = 1, j = 1;
            for (; j < 12; ++j) {
                if (digits[j] < digits[j-p]) break;
                if (digits[j] > digits[j-p]) p = j+1;
            }
            if (j == 12 && 12%p == 0) return x*16+p;
            long step = power(12-j);
            x = x/step*step-1;
        }
    }

    static long key(long x) {
        long y = x, best = x, place = limit/10;
        int shift = 0, period = 12;
        for (int i = 1; i < 12; ++i) {
            y = y%place*10 + y/place;
            if (y == x) {
                period = i;
                break;
            }
            if (y < best) {
                best = y;
                shift = i;
            }
        }

        if (x == limit-1) return limit*12;
        if (shift == 0) return best*12;
        long scale = power(shift);
        if (best%scale != scale-1) return best*12 + period-shift;
        if (best == scale-1) return limit*12 + 12-shift;

        int offset = -shift;
        if (period == 12) best -= scale-1;
        while (offset < 0) {
            long block = floorBlock(best-1);
            best = block/16;
            offset += block%16;
        }
        return best*12 + offset;
    }

    static long solve(int n) {
        long[] keys = new long[n], tmpKeys = new long[n];
        int[] values = new int[n], tmpValues = new int[n];
        long x = 0;
        for (int i = 0; i < n; ++i) {
            x = (920461*x + 800217387569L) % limit;
            keys[i] = key(x);
            values[i] = (int)(x%mod);
        }

        // Three stable passes cover the 44-bit ordering keys.
        for (int shift = 0; shift < 45; shift += 15) {
            int[] pos = new int[32769];
            for (long k : keys) ++pos[1 + (int)((k >> shift) & 32767)];
            for (int j = 1; j < pos.length; ++j) pos[j] += pos[j-1];
            for (int i = 0; i < n; ++i) {
                int j = pos[(int)((keys[i] >> shift) & 32767)]++;
                tmpKeys[j] = keys[i];
                tmpValues[j] = values[i];
            }
            long[] a = keys;
            keys = tmpKeys;
            tmpKeys = a;
            int[] b = values;
            values = tmpValues;
            tmpValues = b;
        }
        long total = 0;
        for (int i = 0; i < n; ++i)
            total = (total + (i+1L)*values[i]) % mod;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
