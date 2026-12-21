class Solver {
    static final int[] choose = {1, 4, 6, 4, 1};

    static int run(int length, int copies) {
        return length >= 3 ? length*copies : 0;
    }

    // From rank ten onward, each additional card makes exactly f[5] new fifteens.
    static long finish(int ranks, int gap, int length, int copies, int cost) {
        int points = run(length, copies);
        if (ranks == 0) return gap + points == 0 ? 1 : 0;
        if (gap + points > 4*ranks*Math.max(0, -cost)) return 0;
        long total = finish(ranks-1, gap+points, 0, 1, cost);
        for (int x = 1; x <= 4; ++x)
            total += choose[x] * finish(ranks-1, gap+x*(x-1+cost), length+1, copies*x, cost);
        return total;
    }

    static long visit(int r, int gap, int length, int copies, int[] f) {
        if (r == 10) return finish(4, gap+2*f[15], length, copies, 2*f[5]-10);
        int points = run(length, copies);
        if (gap + points + 2*f[15] > 160 + 2*(r+9)*(10-r)) return 0;

        long total = visit(r+1, gap+points, 0, 1, f);
        int[] next = f.clone();
        for (int x = 1; x <= 4; ++x) {
            for (int s = 15; s >= r; --s) next[s] += next[s-r];
            total += choose[x] * visit(r+1, gap+x*(x-1-r), length+1, copies*x, next);
        }
        return total;
    }

    static long solve() {
        int[] freq = new int[16];
        freq[0] = 1;
        return visit(1, 0, 0, 1, freq) - 1;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
