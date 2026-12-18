class Solver {
    static long losing(int limit) {
        int size = (int) Math.sqrt(limit) + 1;
        int[] grundy = new int[limit + 1], seen = new int[size];
        long[] freq = new long[size];
        freq[0] = 1;
        for (int n = 1; n <= limit; ++n) {
            for (int j = 1; j * j <= n; ++j)
                seen[grundy[n - j * j]] = n;
            while (seen[grundy[n]] == n)
                ++grundy[n];
            ++freq[grundy[n]];
        }

        // Burnside's lemma for the six permutations of three heaps.
        long ordered = 0;
        for (int x = 0; x < size; ++x)
            for (int y = 0; y < size; ++y)
                if ((x ^ y) < size)
                    ordered += freq[x] * freq[y] * freq[x ^ y];
        return (ordered + (3L * (limit + 1) + 2) * freq[0]) / 6;
    }

    public static void main(String[] args) {
        System.out.println(losing(100000));
    }
}
