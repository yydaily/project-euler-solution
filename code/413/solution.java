class Solver {
    static int rotate(int s, int r, int d) {
        return ((s << r) | (s >>> (d - r))) & ((1 << d) - 1);
    }

    static long count(int d) {
        int mask = (1 << d) - 1;
        int[] image = new int[mask + 1];
        int[] multiple = new int[mask + 1];
        for (int s = 1; s <= mask; ++s) {
            int t = s & (s - 1);
            int bit = 1 << (10 * Integer.numberOfTrailingZeros(s) % d);
            image[s] = image[t] | bit;
            multiple[s] = multiple[t] | (image[t] & bit);
        }
        // Two d-bit masks and one flag for an earlier divisible substring.
        var dp = new java.util.HashMap<Long, Long>();
        dp.put(1L, 1L);
        for (int pos = 0; pos < d; ++pos) {
            var next = new java.util.HashMap<Long, Long>();
            for (var item : dp.entrySet()) {
                long key = item.getKey(), ways = item.getValue();
                int seen = (int)key & mask, twice = (int)(key >> d) & mask;
                int hit = (int)(key >> (2 * d));
                for (int digit = pos == 0 ? 1 : 0; digit < 10; ++digit) {
                    int r = digit % d;
                    int a = rotate(seen, r, d), b = rotate(twice, r, d);
                    int used = hit + (a & 1);
                    if ((b & 1) != 0 || used > 1) continue;
                    int scaled = image[a];
                    int repeated = used == 1 ? 0 : multiple[a] | image[b] | (scaled & 1);
                    long dest = (scaled | 1) | ((long)repeated << d) | ((long)used << (2 * d));
                    next.merge(dest, ways, Long::sum);
                }
            }
            dp = next;
        }
        long total = 0;
        for (var item : dp.entrySet())
            if ((item.getKey() >> (2 * d)) != 0) total += item.getValue();
        return total;
    }

    public static void main(String[] args) {
        long sum = 0;
        for (int d = 1; d <= 19; ++d) sum += count(d);
        System.out.println(sum);
    }
}
