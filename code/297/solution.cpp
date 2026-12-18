#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 total(i64 limit) {
    // sums[i] counts terms in all representations below fib[i].
    vector<i64> fib = {1, 2}, sums = {0, 1};
    int i = 1;
    while (fib[i] < limit) {
        sums.push_back(sums[i] + sums[i - 1] + fib[i - 1]);
        fib.push_back(fib[i] + fib[i - 1]);
        ++i;
    }
    i64 result = 0;
    for (; i >= 0; --i) {
        if (fib[i] <= limit) {
            limit -= fib[i];
            result += sums[i] + limit;
        }
    }
    return result;
}

int main() {
    cout << total(100000000000000000LL) << '\n';
}
