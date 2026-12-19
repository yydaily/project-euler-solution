#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    // seen and unseen distinguish whether 500 has already appeared.
    double seen = 0, unseen = 0;
    for (int k = 499; k >= 0; --k) {
        int fresh = 998 - 2*k, change = 999 - k;
        seen = (1000 + fresh * seen) / change;
        unseen = (1000 + fresh * unseen + seen) / change;
    }
    cout << fixed << setprecision(8) << unseen << '\n';
}
