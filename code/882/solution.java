class Solver {
    static long solve(int n) {
        int unit = 1;
        while (unit <= n) unit *= 2;
        int[] value = new int[n+1];
        long total = 0;
        for (int x = 1; x <= n; ++x) {
            int low = 0, high = Integer.MAX_VALUE;
            for (int bit = 1; bit <= x; bit *= 2) {
                int y = x / (2*bit) * bit + x % bit;
                if ((x & bit) != 0) low = Math.max(low, value[y]);
                else high = Math.min(high, value[y]);
            }
            int step = unit;
            while ((low / step + 1) * step >= high) step /= 2;
            value[x] = (low / step + 1) * step;
            total += (long)x * value[x];
        }
        return (total + unit - 1) / unit;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
