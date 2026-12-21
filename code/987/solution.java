class Solver {
    static int[] start = new int[8], load = new int[13], marked = new int[13], freq = new int[10];
    static int fact[] = {1,1,2,6,24};

    static int colours(int mask, int suits) {
        if (mask == 0) return 1;
        if (suits == 0) return 0;
        int j = 0;
        while ((2 << j) <= mask) ++j;
        int rest = mask ^ (1 << j);
        int ways = colours(rest,suits-1);
        for (int i = 0; i < j; ++i) {
            int diff = start[j]-start[i];
            if ((rest & (1<<i)) != 0 && diff >= 5 && diff <= 8)
                ways += colours(rest ^ (1<<i),suits-1);
        }
        return suits*ways;
    }

    static long avoid(int j, int mask) {
        if (j == 8) {
            long ways = colours(mask,4);
            for (int r = 0; r < 13; ++r)
                ways *= fact[4-marked[r]]/fact[4-load[r]];
            return ways;
        }
        long all = avoid(j+1,mask);
        for (int i = 0; i < 5; ++i) ++marked[(start[j]+i)%13];
        long flush = avoid(j+1,mask | (1<<j));
        for (int i = 0; i < 5; ++i) --marked[(start[j]+i)%13];
        return all-flush;
    }

    static long visit(int j, int low, int divisor) {
        if (j == 8) return avoid(0,0)/divisor;
        long total = 0;
        for (int s = low; s < 10; ++s) {
            start[j] = s;
            boolean valid = true;
            for (int i = 0; i < 5; ++i)
                if (++load[(s+i)%13] > 4) valid = false;
            ++freq[s];
            if (valid) total += visit(j+1,s,divisor*freq[s]);
            --freq[s];
            for (int i = 0; i < 5; ++i) --load[(s+i)%13];
        }
        return total;
    }

    static String solve() {
        return Long.toUnsignedString(visit(0,0,1));
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
