class Solver {
    static long unrestricted(long x) {
        long split = (long) Math.cbrt(x);
        long total = 0;
        for (long b = 2; b <= split; b++) {
            long m = x / b;
            for (long c = b + 1; c < 2 * b; c++) total += m / c;
        }
        long last = x / ((split + 1) * (split + 1));
        for (long k = 1; k <= last; k++) {
            long m = x / k;
            // Up to full every c in (b, 2b) is admissible.
            long full = (long) Math.sqrt(m / 2);
            if (full < split) full = split;
            total += (full - split) * (full + split - 1) / 2;
            for (long b = full + 1; b * b <= m; b++) total += m / b - b;
        }
        return total;
    }

    public static void main(String[] args) {
        long limit = 1000000000000L;
        int bound = (int) Math.sqrt(limit / 6);
        int[] mu = new int[bound + 1];
        mu[1] = 1;
        for (int i = 1; i <= bound; i++)
            if (mu[i] != 0)
                for (int j = i + i; j <= bound; j += i) mu[j] -= mu[i];
        long answer = 0;
        for (int d = 1; d <= bound; d++)
            if (mu[d] != 0) answer += mu[d] * unrestricted(limit / d / d);
        System.out.println(answer);
    }
}
