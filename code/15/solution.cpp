#include <iostream>
using namespace std;

int main() {
    const int n = 20;
    // Choose n of the 2*n moves to go right.
    long long paths = 1;
    for (int i = 1; i <= n; ++i)
        paths = paths * (n + i) / i;  // C(n + i, i)
    cout << paths << '\n';
    return 0;
}
