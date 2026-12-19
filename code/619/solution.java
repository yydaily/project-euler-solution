class Solver {
    static void toggle(java.util.TreeSet<Integer> row, int p) {
        if (!row.remove(p)) row.add(p);
    }

    static long solve(int a, int b) {
        int[] factor = new int[b+1];
        for (int p = 2; p <= b; ++p)
            if (factor[p] == 0)
                for (int j = p; j <= b; j += p) factor[j] = p;

        var basis = new java.util.HashMap<Integer, java.util.TreeSet<Integer>>();
        long ways = 1;
        for (int i = a; i <= b; ++i) {
            var row = new java.util.TreeSet<Integer>();
            for (int x = i; x > 1; x /= factor[x]) toggle(row, factor[x]);
            while (!row.isEmpty()) {
                int p = row.last();
                if (!basis.containsKey(p)) {
                    basis.put(p, row);
                    break;
                }
                for (int q : basis.get(p)) toggle(row, q);
            }
            if (row.isEmpty()) ways = 2*ways % 1000000007;
        }
        return ways-1;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1234567));
    }
}
