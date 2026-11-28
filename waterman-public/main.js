import 'bootstrap/dist/css/bootstrap.min.css';
import 'bootstrap-icons/font/bootstrap-icons.css';
import * as bootstrap from 'bootstrap';
import Alpine from 'alpinejs';
import './style.css';

window.bootstrap = bootstrap;
window.Alpine = Alpine;

// Register your Alpine.data('watermanPublic', ...) store before starting Alpine
Alpine.start();