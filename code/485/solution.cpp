#include <iostream>
#include <vector>
#include <cmath>
#include <algorithm>

long long solve(int u, int k) {
    const int block = 1<<16;
    int limit = (int)std::sqrt(u);
    std::vector<bool> composite(limit+1);
    for (int p = 2; p*p <= limit; p++)
        if (!composite[p])
            for (int j = p*p; j <= limit; j += p) composite[j] = true;

    std::vector<int> rem(block), count(block);
    std::vector<int> index(k), value(k);
    int head = 0, size = 0;
    long long total = 0;
    for (int lo = 1; lo <= u; lo += block) {
        int len = std::min(block,u-lo+1);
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
            if (size > 0 && index[head] <= lo+i-k) {
                head = (head+1)%k;
                size--;
            }
            while (size > 0 && value[(head+size-1)%k] <= v) size--;
            int tail = (head+size)%k;
            index[tail] = lo+i;
            value[tail] = v;
            size++;
            if (lo+i >= k) total += value[head];
        }
    }
    return total;
}

int main() {
    std::cout << solve(100000000, 100000) << '\n';
}
