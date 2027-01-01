class Solver {
    static long sector(long limit) {
        long x = 1;
        while (x*x <= limit) ++x;
        long y = x-1, count = 0;
        for (long i = 1; i < x; ++i) {
            while (i*i + i*y + y*y > limit) --y;
            count += y + 1;
        }
        return count;
    }

    static long solve(int n) {
        int[] weights = new int[n+1];
        java.util.Arrays.fill(weights, 1);
        for (int p = 2; p <= n; ++p) {
            if (weights[p] == 1)
                for (int j = p; j <= n; j += p) weights[j] *= 2;
        }

        long square = (long)n*n;
        long total = sector(square);
        for (int i = 2; i <= n; ++i) {
            long limit = square / ((long)i*i);
            if (i % 3 != 1) limit /= 3;
            total += 3 * weights[i] * sector(limit);
        }
        return 2 * total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000000));
    }
}
