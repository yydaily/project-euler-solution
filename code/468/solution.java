class Solver {
    static long solve(int n) {
        long mod = 1000000993;
        int[] index = new int[n+1];
        int[] primes = new int[n/2+3];
        int count = 1;
        primes[0] = 1;
        // Store the smallest prime factor as its index in the prime list.
        for (int p = 2; p <= n; p++) {
            if (index[p] != 0) continue;
            index[p] = count;
            primes[count++] = p;
            if (p <= n/p)
                for (int k = p*p; k <= n; k += p)
                    if (index[k] == 0) index[k] = index[p];
        }
        primes[count] = n+1;
        int size = 1;
        while (size < count) size *= 2;
        long[] prod = new long[2*size];
        long[] weight = new long[2*size];
        for (int i = 1; i < 2*size; i++) prod[i] = 1;
        for (int i = 0; i < count; i++) weight[size+i] = primes[i+1]-primes[i];
        for (int i = size-1; i > 0; i--) weight[i] = weight[2*i]+weight[2*i+1];

        long total = 2*n;
        for (int r = 1; r <= n/2; r++) {
            int a = n-r+1, b = r;
            while (a > 1 || b > 1) {
                int i = a > 1 ? index[a] : index[b];
                if (b > 1 && index[b] < i) i = index[b];
                int p = primes[i], node = size+i;
                long value = prod[node];
                while (a%p == 0) {
                    value *= p;
                    a /= p;
                }
                while (b%p == 0) {
                    value /= p;
                    b /= p;
                }
                if (value == prod[node]) continue;
                // The leaf stores the exact prime power, at most n.
                prod[node] = value;
                weight[node] = value*(primes[i+1]-p)%mod;
                for (node /= 2; node > 0; node /= 2) {
                    int left = 2*node;
                    prod[node] = prod[left]*prod[left+1]%mod;
                    weight[node] = (weight[left]+prod[left]*weight[left+1])%mod;
                }
            }
            total += weight[1]*(2*r == n ? 1 : 2);
        }
        return total%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(11111111));
    }
}
