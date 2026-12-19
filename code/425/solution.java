class Solver {
    static int root(int[] parent, int x) {
        while (parent[x] != x) {
            parent[x] = parent[parent[x]];
            x = parent[x];
        }
        return x;
    }

    public static void main(String[] args) {
        int limit = 10000000;
        boolean[] composite = new boolean[limit + 1];
        for (int i = 2; i * i <= limit; i++)
            if (!composite[i])
                for (int j = i * i; j <= limit; j += i) composite[j] = true;
        int[] parent = new int[limit + 1];
        long total = 0;
        for (int p = 2; p <= limit; p++) {
            if (composite[p]) continue;
            parent[p] = p;
            int leader = p;
            for (int place = 1; place <= p; place *= 10) {
                int base = p - p / place % 10 * place;
                // Removing the leading digit must leave the expected length.
                if (place > 1 && p / place < 10 && base < place / 10) base += place;
                for (int q = base; q < p; q += place) {
                    if (parent[q] == 0) continue;
                    int other = root(parent, q);
                    if (other < leader) {
                        parent[leader] = other;
                        leader = other;
                    } else {
                        parent[other] = leader;
                    }
                }
            }
            if (leader != 2) total += p;
        }
        System.out.println(total);
    }
}
