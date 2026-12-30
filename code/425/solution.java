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
        // Index i represents the odd number 2*i + 1.
        int size = (limit + 1) / 2;
        boolean[] composite = new boolean[size];
        for (int i = 3; i * i <= limit; i += 2)
            if (!composite[i / 2])
                for (int j = i * i / 2; j < size; j += i) composite[j] = true;
        int[] parent = new int[size];
        long total = 0;
        for (int p = 3; p <= limit; p += 2) {
            int index = p / 2;
            if (composite[index]) continue;
            // The only neighbors of 2 are 3, 5 and 7. Use the index of 3 as their root.
            if (p < 10) {
                parent[index] = 1;
                continue;
            }
            parent[index] = index;
            int leader = index;
            for (int place = 1; place <= p; place *= 10) {
                int base = p - p / place % 10 * place;
                // Removing the leading digit must leave the expected length.
                if (place > 1 && p / place < 10 && base < place / 10) base += place;
                int step = place == 1 ? 1 : place / 2;
                for (int q = base / 2; q < index; q += step) {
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
            if (leader != 1) total += p;
        }
        System.out.println(total);
    }
}
