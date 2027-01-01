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
        short[] high = new short[n];
        long[] data = new long[n];
        int[] ends = new int[4096], pos = new int[4096];
        long x = 0;
        for (int i = 0; i < n; ++i) {
            x = (920461*x + 800217387569L) % limit;
            long order = key(x);
            high[i] = (short)(order >> 32);
            data[i] = ((order & 0xffffffffL) << 31) | (x % mod);
            ++ends[high[i]];
        }

        // Partition by the top 12 bits in place.
        int start = 0, largest = 0;
        for (int b = 0; b < 4096; ++b) {
            largest = Math.max(largest, ends[b]);
            pos[b] = start;
            start += ends[b];
            ends[b] = start;
        }
        for (int b = 0; b < 4096; ++b) {
            while (pos[b] < ends[b]) {
                int i = pos[b], j = pos[high[i]]++;
                short h = high[i]; high[i] = high[j]; high[j] = h;
                long v = data[i]; data[i] = data[j]; data[j] = v;
            }
        }

        // Reuse a buffer as large as the largest bucket for four stable byte passes.
        long[] tmp = new long[largest];
        int[] freq = new int[256];
        start = 0;
        for (int end : ends) {
            if (end == start) continue;
            long[] src = data, dst = tmp;
            int from = start, to = 0;
            for (int shift = 31; shift < 63; shift += 8) {
                java.util.Arrays.fill(freq, 0);
                for (int i = 0; i < end-start; ++i)
                    ++freq[(int)((src[from+i] >> shift) & 255)];
                int offset = 0;
                for (int j = 0; j < 256; ++j) {
                    int size = freq[j];
                    freq[j] = offset;
                    offset += size;
                }
                for (int i = 0; i < end-start; ++i) {
                    long v = src[from+i];
                    int j = (int)((v >> shift) & 255);
                    dst[to+freq[j]++] = v;
                }
                long[] array = src; src = dst; dst = array;
                int base = from; from = to; to = base;
            }
            start = end;
        }

        long total = 0;
        for (int i = 0; i < n; ++i)
            total = (total + (i+1L)*(data[i] & 0x7fffffff)) % mod;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
