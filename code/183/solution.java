class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static int contribution(int n) {
        int k = (int) (n / Math.E);
        // Compare P(k+1) / P(k) with 1 using logarithms.
        if (Math.log((double) n / (k + 1)) > k * Math.log1p(1.0 / k)) ++k;

        int denominator = k / gcd(n, k);
        for (int p : new int[]{2, 5}) {
            while (denominator % p == 0) denominator /= p;
        }
        return denominator == 1 ? -n : n;
    }

    public static void main(String[] args) {
        int total = 0;
        for (int n = 5; n <= 10000; ++n) total += contribution(n);
        System.out.println(total);
    }
}
