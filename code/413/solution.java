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
        if (d % 2 != 0 && d % 5 != 0) {
            // For k distinct residues, process prefixes of lengths k-1 then k.
            var layers = new java.util.ArrayList<java.util.ArrayList<Integer>>();
            for (int k = 0; k <= d; ++k) layers.add(new java.util.ArrayList<>());
            for (int s = 1; s <= mask; s += 2) layers.get(Integer.bitCount(s)).add(s);
            long[][] dp = new long[2][1 << (d - 1)];
            dp[0][0] = 1;
            for (int k = 1; k <= d; ++k) {
                for (int hit = 0; hit <= 1; ++hit) {
                    for (int s : layers.get(k)) {
                        long ways = dp[hit][s >> 1];
                        if (ways == 0) continue;
                        for (int digit = k == 1 || hit == 1 ? 1 : 0; digit < 10; ++digit) {
                            int a = rotate(s, digit % d, d);
                            int used = hit + (a & 1);
                            if (used <= 1) dp[used][image[a] >> 1] += ways;
                        }
                    }
                }
            }
            return dp[1][mask >> 1];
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
