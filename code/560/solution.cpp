#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(long long x, int k) {
    long long result = 1;
    x = (x+MOD)%MOD;
    for (; k > 0; k >>= 1) {
        if ((k&1) != 0) result = result*x%MOD;
        x = x*x%MOD;
    }
    return result;
}

void walsh(std::vector<long long>& values) {
    int size = (int)values.size();
    for (int step = 1; step < size; step *= 2) {
        for (int i = 0; i < size; i += 2*step) {
            for (int j = i; j < i+step; ++j) {
                long long a = values[j], b = values[j+step];
                values[j] = a+b;
                values[j+step] = a-b;
            }
        }
    }
}

long long solve(int n, int k) {
    int width = 2;
    while (width*width < n) width *= 2;
    std::vector<long long> first(width);
    first[0] = (n-1)/2;
    std::vector<bool> composite(n/2);
    int index = 1;
    for (int p = 3; p < n; p += 2) {
        if (composite[p/2]) continue;
        ++index;
        if ((long long)p*p >= n) continue;
        // A composite odd pile always belongs to the first row.
        for (int i = p*p/2; i < n/2; i += p) {
            if (!composite[i]) {
                composite[i] = true;
                ++first[index];
            }
        }
    }
    // Pile 1 and the odd primes.
    for (int j = 1; j < width && j <= index; ++j) ++first[j];

    int rows = 1;
    while (rows*width <= index) rows *= 2;
    walsh(first);
    long long total = 0;
    if (rows == 1) {
        for (long long x : first) total += power(x, k);
    } else {
        int last = index/width, used = index%width+1;
        std::vector<long long> column(rows);
        column[0] = first[0];
        for (int i = 1; i < last; ++i) column[i] = width;
        column[last] = used;
        walsh(column);
        for (long long x : column) total += power(x, k);

        // In every other column only the first and last occupied rows contribute.
        std::vector<long long> tail(width);
        for (int i = 0; i < used; ++i) tail[i] = 1;
        walsh(tail);
        for (int j = 1; j < width; ++j)
            total += rows/2 * (power(first[j]+tail[j], k)+power(first[j]-tail[j], k));
    }
    return total%MOD*power(rows*width, (int)MOD-2)%MOD;
}

int main() {
    std::cout << solve(10000000, 10000000) << '\n';
}
