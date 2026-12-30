class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long count(int limit) {
        int cap = 2 * limit - 1;
        int largest = (int)Math.sqrt(cap / 5);
        int bound = largest * largest / 4;
        // Add one prime at a time. Ascending indices include higher powers of p.
        short[] divisors = new short[bound + 1];
        java.util.Arrays.fill(divisors, (short) 1);
        for (int p = 2; p <= bound; ++p) {
            if (divisors[p] != 1) continue;
            for (int i = 1; i <= bound / p; ++i) divisors[p*i] += divisors[i];
        }

        long total = 0;
        int[] prefix = new int[largest + 1];
        for (int g = 2; g <= largest; ++g) {
            int weight = 0;
            prefix[0] = 0;
            for (int t = g % 2; t < g; t += 2) {
                weight += (t == 0 ? 1 : 2) * divisors[(g * g - t * t) / 4];
                prefix[t] = prefix[t + 1] = weight;
            }
            int radius = cap / (g * g);
            int step = g % 2 == 0 ? 1 : 2;
            for (int a = 1; 2 * a * a <= radius; a += step) {
                for (int b = a + step; a * a + b * b <= radius; b += step) {
                    if (gcd(a, b) == 1) total += prefix[(g * a - 1) / b];
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(10000000));
    }
}
