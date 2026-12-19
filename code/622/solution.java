class Solver {
    static long fixed(int k) {
        // Sum d+1 over the divisors d of 2^k-1.
        long n = (1L << k)-1;
        long sigma = 1, count = 1;
        for (long p = 3; p*p <= n; p += 2) {
            if (n%p != 0) continue;
            long series = 1, terms = 1;
            while (n%p == 0) {
                n /= p;
                series = series*p + 1;
                ++terms;
            }
            sigma *= series;
            count *= terms;
        }
        if (n > 1) {
            sigma *= n+1;
            count *= 2;
        }
        return sigma+count;
    }

    static long exact(int k) {
        long answer = fixed(k);
        for (int j = 1; j < k; ++j)
            if (k%j == 0) answer -= exact(j);
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(exact(60));
    }
}
