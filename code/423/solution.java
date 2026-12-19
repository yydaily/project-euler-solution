class Solver {
    public static void main(String[] args) {
        int limit = 50000000, mod = 1000000007;
        boolean[] composite = new boolean[limit + 1];
        for (int i = 2; i * i <= limit; i++)
            if (!composite[i])
                for (int j = i * i; j <= limit; j += i) composite[j] = true;
        int[] inv = new int[limit];
        inv[1] = 1;
        int k = 0, r = 0;
        long count = 6, boundary = 6, total = 6;
        for (int i = 1; i < limit; i++) {
            if (i > 1) inv[i] = mod - (int) ((long) (mod / i) * inv[mod % i] % mod);
            // boundary counts sequences of length i with exactly k equal pairs.
            if (!composite[i + 1]) {
                k++;
                long scaled = boundary * inv[k] % mod;
                count = (6 * count + scaled * r) % mod;
                boundary = scaled * i % mod;
            } else {
                r++;
                count = (6 * count - boundary + mod) % mod;
                boundary = boundary * (5 * i) % mod * inv[r] % mod;
            }
            total += count;
        }
        System.out.println(total % mod);
    }
}
