class Solver {
    static int finish(int x) {
        if (x <= 3) return x == 2 ? 2 : 4;
        // y and x-y have identical first squares modulo x.
        int size = x/2-1, z = x;
        int[] active = new int[size], seen = new int[x+x/4];
        for (int i = 0; i < size; ++i) active[i] = i+2;
        while (size > 1) {
            if (z > seen.length) seen = new int[2*z];
            int count = 0;
            for (int i = 0; i < size; ++i) {
                int y = (int)((long)active[i]*active[i] % z);
                if (y > 1 && seen[y] != z) {
                    seen[y] = z;
                    active[count++] = y;
                }
            }
            size = count;
            ++z;
        }
        if (size == 1) {
            long y = active[0];
            while (y > 1) {
                y = y*y % z;
                ++z;
            }
        }
        return z;
    }

    // end is the latest terminal index reachable from high.
    static int search(int low, int high, int end, int best) {
        if (end-high+1 > best) best = end-high+1;
        if (end-low+1 <= best) return best;
        int mid = (low+high)/2;
        best = search(low, mid, finish(mid), best);
        return search(mid+1, high, end, best);
    }

    static int solve(int n) {
        return search(2, n, finish(n), 1);
    }

    public static void main(String[] args) {
        System.out.println(solve(3000000));
    }
}
