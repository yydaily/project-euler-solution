class Solver {
    static long solve(int u, int k) {
        final int block = 1<<16;
        int limit = (int)Math.sqrt(u);
        boolean[] composite = new boolean[limit+1];
        for (int p = 2; p*p <= limit; p++)
            if (!composite[p])
                for (int j = p*p; j <= limit; j += p) composite[j] = true;

        int[] rem = new int[block], count = new int[block];
        int capacity = Math.min(k, 2*limit);
        int[] index = new int[capacity], value = new int[capacity];
        int head = 0, size = 0, baseline = 0;
        long total = 0;
        for (int lo = 1; lo <= u; lo += block) {
            int len = Math.min(block,u-lo+1);
            for (int i = 0; i < len; i++) {
                rem[i] = lo+i;
                count[i] = 1;
            }
            for (int p = 2; p*p < lo+len; p++) {
                if (composite[p]) continue;
                for (int i = (p-lo%p)%p; i < len; i += p) {
                    int e = 1;
                    while (rem[i]%p == 0) {
                        rem[i] /= p;
                        e++;
                    }
                    count[i] *= e;
                }
            }
            // Keep the deque across blocks, discarding older dominated entries.
            for (int i = 0; i < len; i++) {
                int v = count[i]*(rem[i] > 1 ? 2 : 1);
                // Every window contains a multiple of each number from 1 to k.
                if (lo+i <= k) baseline = Math.max(baseline, v);
                if (size > 0 && index[head] <= lo+i-k) {
                    head = (head+1)%capacity;
                    size--;
                }
                if (v > baseline) {
                    while (size > 0 && value[(head+size-1)%capacity] <= v) size--;
                    int tail = (head+size)%capacity;
                    index[tail] = lo+i;
                    value[tail] = v;
                    size++;
                }
                if (lo+i >= k) total += size > 0 ? value[head] : baseline;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000, 100000));
    }
}
