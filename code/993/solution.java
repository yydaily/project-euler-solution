class Solver {
    static long solve(long n) {
        final int start = 37485, end = 41653;
        int[] line = new int[4096], snapshot = new int[4096];
        int[] position = new int[end], count = new int[end];
        int x = 128, used = 0, floor = 4096, peak = 0;
        int origin = 0, initial = 0;
        for (int step = 0; step < end; ++step) {
            if (step == start) {
                for (int i = 0; i < 4096; ++i) snapshot[i] = line[i];
                origin = x;
                initial = used;
            }
            if (step >= start && x-1 < floor) floor = x-1;
            position[step] = x-128;
            count[step] = -1;
            if (line[x] == 1 && line[x+1] == 1) {
                line[x+1] = 0;
                --used;
                --x;
            } else if (line[x] == 1) {
                line[x] = 0;
                --used;
                x += 2;
            } else if (line[x+1] == 1) {
                line[x+1] = 0;
                line[x] = 1;
                x += 2;
            } else {
                if (line[x-1] != 0) return -1;
                count[step] = used;
                if (step >= start && used > peak) peak = used;
                line[x-1] = line[x] = line[x+1] = 1;
                used += 3;
                x -= 2;
            }
        }

        int shift = x-origin, gain = used-initial;
        if (shift <= 0 || gain <= 0) return -1;
        for (int i = floor; i < 4096; ++i)
            if (snapshot[i] != (i+shift < 4096 ? line[i+shift] : 0)) return -1;
        for (int i = 0; i < start; ++i)
            if (count[i] >= 0 && count[i] >= n-2) return position[i];
        long cycles = n-2 <= peak ? 0 : (n-3-peak)/gain+1;
        for (int i = start; i < end; ++i)
            if (count[i] >= 0 && count[i]+cycles*gain >= n-2)
                return position[i]+cycles*shift;
        return -1;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
